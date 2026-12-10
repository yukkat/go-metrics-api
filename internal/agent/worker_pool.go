package agent

import (
	"net/http"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/model"
	"go.uber.org/zap"
)

// MetricsChunkSize — сколько метрик отправляется в одном запросе.
const MetricsChunkSize = 10

// Worker — воркер пула, который забирает части метрик из канала и отправляет их.
// Количество запущенных воркеров задаёт верхнюю границу одновременных запросов.
func RunWorker(
	client *http.Client,
	serverURL string,
	key string,
	jobs <-chan []model.Metrics,
) {
	for metrics := range jobs {
		if err := SendMetricsBatch(client, serverURL, key, metrics); err != nil {
			logger.Log.Error("failed to send metrics batch", zap.Error(err))
		}
	}
}
