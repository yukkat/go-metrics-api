package handler

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

type UpdateHandlerBatch struct {
	storage repository.Storage
}

func NewUpdateHandlerBatch(storage repository.Storage) *UpdateHandlerBatch {
	return &UpdateHandlerBatch{storage: storage}
}

func (h *UpdateHandlerBatch) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var metrics []model.Metrics
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&metrics); err != nil {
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

	h.storage.UpdateMetrics(metrics)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}"))
}
