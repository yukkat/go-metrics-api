package main

import (
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/agent"
	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/middleware"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

func main() {
	config := parseFlags()

	host := fmt.Sprintf("http://%s", config.flagRunAddr)

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &middleware.GzipTransport{Transport: http.DefaultTransport},
	}

	if err := logger.Initialize(config.flagLogLevel); err != nil {
		panic(err)
	}

	logger.Log.Info("Running agent", zap.String("address", config.flagRunAddr))

	var storage = repository.NewMemStorage()

	pollTicker := time.NewTicker(time.Duration(config.flagPollInterval * int(time.Second)))
	reportTicker := time.NewTicker(time.Duration(config.flagReportInterval * int(time.Second)))

	defer pollTicker.Stop()
	defer reportTicker.Stop()

	for {
		select {
		case <-pollTicker.C:
			agent.CollectMetrics(storage)

		case <-reportTicker.C:
			if err := agent.SendMetricsJSONWithKey(client, host, storage, config.flagHashKey); err != nil {
				logger.Log.Error("failed to send metrics", zap.Error(err))
			}
		}
	}
}
