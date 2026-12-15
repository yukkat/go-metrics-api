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
		logger.Log.Fatal("failed to read envs", zap.Error(err))
	}
	if err := validateConfig(&config); err != nil {
		logger.Log.Error("invalid config", zap.Error(err))
	}

	return config
}

// validateConfig проверяет значения из флагов и переменных окружения
// одинаково, независимо от источника.
func validateConfig(c *Config) error {
	if c.flagRateLimit < 1 {
		invalid := c.flagRateLimit
		c.flagRateLimit = defConfig.flagRateLimit

		return fmt.Errorf("invalid rate limit %d: must be greater than 0", invalid)
	}

	return nil
}

func readEnvs(c *Config) error {
	// для случаев, когда переменная окружения ADDRESS задана,
	// переопределим адрес запуска сервера,
	// даже если он был передан через аргумент командной строки
	if envRunAddr, ok := os.LookupEnv("ADDRESS"); ok {
		c.flagRunAddr = envRunAddr
	}
	if envLogLevel, ok := os.LookupEnv("LOG_LEVEL"); ok {
		c.flagLogLevel = envLogLevel
	}
	if envHashKey, ok := os.LookupEnv("KEY"); ok {
		c.flagHashKey = envHashKey
	}
	if reportInterval, ok := os.LookupEnv("REPORT_INTERVAL"); ok {
		value, err := strconv.Atoi(reportInterval)
		if err != nil {
			return fmt.Errorf("invalid REPORT_INTERVAL %q: %w", reportInterval, err)
		}

		c.flagReportInterval = value
	}
	if pollInterval, ok := os.LookupEnv("POLL_INTERVAL"); ok {
		value, err := strconv.Atoi(pollInterval)
		if err != nil {
			return fmt.Errorf("invalid POLL_INTERVAL %q: %w", pollInterval, err)
		}

		c.flagPollInterval = value
	}
	if rateLimit, ok := os.LookupEnv("RATE_LIMIT"); ok {
		value, err := strconv.Atoi(rateLimit)
		if err != nil {
			return fmt.Errorf("invalid RATE_LIMIT %q: %w", rateLimit, err)
		}

		c.flagRateLimit = value
	}
	return nil
}
