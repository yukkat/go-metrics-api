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
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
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
	gauges := storage.GetAllGauges()
	counters := storage.GetAllCounters()
	if len(gauges)+len(counters) == 0 {
		return nil
	}

	metrics := make([]model.Metrics, 0, len(gauges)+len(counters))

	for _, m := range gauges {
		value, err := strconv.ParseFloat(m.Value, 64)
		if err != nil {
			return fmt.Errorf("parse gauge %s: %w", m.Name, err)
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
			return fmt.Errorf("parse counter %s: %w", m.Name, err)
		}
		metrics = append(metrics, model.Metrics{
			ID:    m.Name,
			MType: model.Counter,
			Delta: &delta,
		})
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
		return helpers.SendJSONHelperWithKey(client, body, url, key)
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
