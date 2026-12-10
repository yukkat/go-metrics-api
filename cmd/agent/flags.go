package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"go.uber.org/zap"
)

type Config struct {
	flagRunAddr        string
	flagReportInterval int
	flagPollInterval   int
	flagLogLevel       string
	flagHashKey        string
	flagRateLimit      int
}

var defConfig = Config{
	flagRunAddr:        "localhost:8080",
	flagPollInterval:   2,
	flagReportInterval: 10,
	flagLogLevel:       "info",
	flagHashKey:        "",
	flagRateLimit:      1,
}

// parseFlags обрабатывает аргументы командной строки
// и сохраняет их значения в соответствующих переменных
func parseFlags() Config {
	var config = Config{
		flagRunAddr:        defConfig.flagRunAddr,
		flagPollInterval:   defConfig.flagPollInterval,
		flagReportInterval: defConfig.flagReportInterval,
		flagLogLevel:       defConfig.flagLogLevel,
		flagHashKey:        defConfig.flagHashKey,
		flagRateLimit:      defConfig.flagRateLimit,
	}

	// регистрируем переменную flagRunAddr
	// как аргумент -a со значением :8080 по умолчанию
	flag.StringVar(&config.flagRunAddr, "a", defConfig.flagRunAddr, "address and port to run server")
	flag.StringVar(&config.flagLogLevel, "log-level", defConfig.flagLogLevel, "log level")
	flag.IntVar(&config.flagPollInterval, "p", defConfig.flagPollInterval, "poll interval in seconds")
	flag.IntVar(&config.flagReportInterval, "r", defConfig.flagReportInterval, "report interval in seconds")
	flag.StringVar(&config.flagHashKey, "k", defConfig.flagHashKey, "hash key")
	flag.IntVar(&config.flagRateLimit, "l", defConfig.flagRateLimit, "max concurrent requests to server")
	// парсим переданные серверу аргументы в зарегистрированные переменные
	flag.Parse()

	if err := readEnvs(&config); err != nil {
		logger.Log.Error("failed to read envs", zap.Error(err))
	}

	return config
}

func readEnvs(c *Config) error {
	// для случаев, когда в переменной окружения ADDRESS присутствует непустое значение,
	// переопределим адрес запуска сервера,
	// даже если он был передан через аргумент командной строки
	if envRunAddr := os.Getenv("ADDRESS"); envRunAddr != "" {
		c.flagRunAddr = envRunAddr
	}
	if envLogLevel := os.Getenv("LOG_LEVEL"); envLogLevel != "" {
		c.flagLogLevel = envLogLevel
	}
	if envHashKey := os.Getenv("KEY"); envHashKey != "" {
		c.flagHashKey = envHashKey
	}
	if reportInterval := os.Getenv("REPORT_INTERVAL"); reportInterval != "" {
		value, err := strconv.Atoi(reportInterval)
		if err != nil {
			return fmt.Errorf("invalid REPORT_INTERVAL %q: %w", reportInterval, err)
		}

		c.flagReportInterval = value
	}
	if pollInterval := os.Getenv("POLL_INTERVAL"); pollInterval != "" {
		value, err := strconv.Atoi(pollInterval)
		if err != nil {
			return fmt.Errorf("invalid POLL_INTERVAL %q: %w", pollInterval, err)
		}

		c.flagPollInterval = value
	}
	if rateLimit := os.Getenv("RATE_LIMIT"); rateLimit != "" {
		value, err := strconv.Atoi(rateLimit)
		if err != nil {
			return fmt.Errorf("invalid RATE_LIMIT %q: %w", rateLimit, err)
		}
		if value < 1 {
			return fmt.Errorf("invalid RATE_LIMIT %q: must be greater than 0", rateLimit)
		}

		c.flagRateLimit = value
	}
	return nil
}
