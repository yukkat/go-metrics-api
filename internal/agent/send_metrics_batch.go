package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/yukkat/go-metrics-api/internal/helpers"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

func SendMetricsJSON(
	client *http.Client,
	serverURL string,
	storage *repository.MemStorage,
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
			return err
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
			return err
		}
		metrics = append(metrics, model.Metrics{
			ID:    m.Name,
			MType: model.Counter,
			Delta: &delta,
		})
	}

	body, err := json.Marshal(metrics)
	if err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	url := fmt.Sprintf("%s/updates/", serverURL)
	return helpers.SendJSONHelper(client, body, url)
}
