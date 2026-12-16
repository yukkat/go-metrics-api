package main

import (
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/agent"
	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/middleware"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

func main() {
	config, configErr := parseFlags()

	host := fmt.Sprintf("http://%s", config.flagRunAddr)

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &middleware.GzipTransport{
			Transport: http.DefaultTransport,
			Key:       config.flagHashKey,
		},
	}

	if err := logger.Initialize(config.flagLogLevel); err != nil {
		panic(err)
	}

	// Некорректная конфигурация — сразу завершаем процесс с ненулевым
	// кодом, а не стартуем молча с неожиданными параметрами.
	if configErr != nil {
		logger.Log.Fatal("invalid agent config", zap.Error(configErr))
	}

	logger.Log.Info("Running agent", zap.String("address", config.flagRunAddr))

	var storage = repository.NewMemStorage()

	// Канал задач для пула воркеров: одна задача — одна часть метрик.
	jobs := make(chan []model.Metrics, config.flagRateLimit)

	// Запускаем пул воркеров. Их количество ограничивает число
	// одновременно исходящих запросов на сервер сверху.
	for i := 0; i < config.flagRateLimit; i++ {
		go agent.RunWorker(client, host, config.flagHashKey, jobs)
	}

	// Сбор метрик (опрос runtime) идёт в отдельной горутине.
	go func() {
		pollTicker := time.NewTicker(time.Duration(config.flagPollInterval * int(time.Second)))
		defer pollTicker.Stop()

		for range pollTicker.C {
			agent.CollectMetrics(storage)
		}
	}()

	// Сбор системных метрик через gopsutil идёт в отдельной горутине.
	go func() {
		pollTicker := time.NewTicker(time.Duration(config.flagPollInterval * int(time.Second)))
		defer pollTicker.Stop()

		for range pollTicker.C {
			agent.CollectSystemMetrics(storage)
		}
	}()

	// Отправка метрик идёт в основной горутине через пул воркеров.
	reportTicker := time.NewTicker(time.Duration(config.flagReportInterval * int(time.Second)))
	defer reportTicker.Stop()

	for range reportTicker.C {
		metrics := agent.BuildMetrics(storage)
		for _, chunk := range agent.SplitMetrics(metrics, agent.MetricsChunkSize) {
			jobs <- chunk
		}
	}
}
