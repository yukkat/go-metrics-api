package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

const idempotencyTTL = 10 * time.Minute

type UpdateHandlerBatch struct {
	storage repository.Storage

	mu      sync.Mutex
	applied map[string]time.Time
}

func NewUpdateHandlerBatch(storage repository.Storage) *UpdateHandlerBatch {
	return &UpdateHandlerBatch{
		storage: storage,
		applied: make(map[string]time.Time),
	}
}

// markIfNew возвращает true, если батч с таким ID уже был применён
// (или обрабатывается), и false, если ID новый и батч нужно обработать.
func (h *UpdateHandlerBatch) markIfNew(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	for key, appliedAt := range h.applied {
		if now.Sub(appliedAt) > idempotencyTTL {
			delete(h.applied, key)
		}
	}

	if _, ok := h.applied[id]; ok {
		return true
	}

	h.applied[id] = now
	return false
}

func (h *UpdateHandlerBatch) unmark(id string) {
	h.mu.Lock()
	delete(h.applied, id)
	h.mu.Unlock()
}

func (h *UpdateHandlerBatch) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		logger.Log.Debug("cannot read request body", zap.Error(err))
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var metrics []model.Metrics
	var batchID string

	var batch model.MetricsBatch
	if err := json.Unmarshal(data, &batch); err == nil && batch.Metrics != nil {
		metrics = batch.Metrics
		batchID = batch.ID
	} else if err := json.Unmarshal(data, &metrics); err != nil {
		logger.Log.Debug("cannot decode request JSON body", zap.Error(err))
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	for _, metric := range metrics {
		switch metric.MType {
		case model.Gauge:
			if metric.Value == nil {
				http.Error(w, "invalid gauge value", http.StatusBadRequest)
				return
			}
		case model.Counter:
			if metric.Delta == nil {
				http.Error(w, "invalid counter value", http.StatusBadRequest)
				return
			}
		default:
			http.Error(w, "invalid metric type", http.StatusBadRequest)
			return
		}
	}

	if batchID != "" {
		if h.markIfNew(batchID) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
			return
		}
	}

	if err := h.storage.UpdateMetrics(metrics); err != nil {
		if batchID != "" {
			h.unmark(batchID)
		}
		logger.Log.Error("failed to update metrics batch", zap.Error(err))
		http.Error(w, "failed to update metrics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}"))
}
