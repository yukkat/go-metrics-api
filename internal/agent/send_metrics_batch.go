package agent

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/yukkat/go-metrics-api/internal/helpers"
	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
	"go.uber.org/zap"
)

var retryDelays = []time.Duration{time.Second, 3 * time.Second, 5 * time.Second}

func SendMetricsJSON(
	client *http.Client,
	serverURL string,
	storage *repository.MemStorage,
) error {
	return SendMetricsJSONWithKey(client, serverURL, storage, "")
}

func SendMetricsJSONWithKey(
	client *http.Client,
	serverURL string,
	storage *repository.MemStorage,
	key string,
) error {
	return SendMetricsBatch(client, serverURL, key, BuildMetrics(storage))
}

// BuildMetrics собирает текущий снимок метрик из хранилища в формате модели.
func BuildMetrics(storage *repository.MemStorage) []model.Metrics {
	gauges := storage.GetAllGauges()
	counters := storage.GetAllCounters()

	metrics := make([]model.Metrics, 0, len(gauges)+len(counters))

	for _, m := range gauges {
		value, err := strconv.ParseFloat(m.Value, 64)
		if err != nil {
			logger.Log.Warn("failed to parse gauge value", zap.String("name", m.Name), zap.String("value", m.Value), zap.Error(err))
			continue
		}
		metrics = append(metrics, model.Metrics{
			ID:    m.Name,
			MType: model.Gauge,
			Value: &value,
		})
	}

	for _, m := range counters {
		delta, err := strconv.ParseInt(m.Value, 10, 64)
		if err != nil {
			continue
		}
		metrics = append(metrics, model.Metrics{
			ID:    m.Name,
			MType: model.Counter,
			Delta: &delta,
		})
	}

	return metrics
}

// SplitMetrics режет снимок метрик на части заданного размера.
func SplitMetrics(metrics []model.Metrics, size int) [][]model.Metrics {
	if size < 1 {
		size = 1
	}

	chunks := make([][]model.Metrics, 0, (len(metrics)+size-1)/size)
	for start := 0; start < len(metrics); start += size {
		end := start + size
		if end > len(metrics) {
			end = len(metrics)
		}
		chunks = append(chunks, metrics[start:end])
	}

	return chunks
}

// SendMetricsBatch отправляет одну часть метрик на сервер.
func SendMetricsBatch(
	client *http.Client,
	serverURL string,
	key string,
	metrics []model.Metrics,
) error {
	if len(metrics) == 0 {
		return nil
	}

	batch := model.MetricsBatch{
		ID:      newBatchID(),
		Metrics: metrics,
	}

	body, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	url := fmt.Sprintf("%s/updates/", serverURL)
	return sendWithRetry(func() error {
		return helpers.SendJSONHelper(client, body, url)
	})
}

// newBatchID возвращает идентификатор батча, общий для всех попыток отправки.
func newBatchID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}

	return hex.EncodeToString(buf)
}

func sendWithRetry(send func() error) error {
	err := send()
	for _, delay := range retryDelays {
		if err == nil || !isRetriableSendError(err) {
			return err
		}

		time.Sleep(delay)
		err = send()
	}

	return err
}

func isRetriableSendError(err error) bool {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}

	var statusErr *helpers.StatusError
	return errors.As(err, &statusErr) && statusErr.StatusCode >= http.StatusInternalServerError
}
