package main

import (
	"flag"
	"os"
	"strconv"
)

const (
	defaultRunAddr         = "localhost:8080"
	defaultLogLevel        = "info"
	defaultStoreInterval   = 300
	defaultFileStoragePath = ""
	defaultRestore         = false
	defaultDatabaseDSN     = ""
	defaultHashKey         = ""
)

// неэкспортированная переменная flagRunAddr содержит адрес и порт для запуска сервера
var (
	flagRunAddr         string
	flagLogLevel        string
	flagStoreInterval   int
	flagFileStoragePath string
	flagRestore         bool
	flagDatabaseDSN     string
	flagHashKey         string
)

// parseFlags обрабатывает аргументы командной строки
// и сохраняет их значения в соответствующих переменных
func parseFlags() {
	// регистрируем переменную flagRunAddr
	// как аргумент -a со значением :8080 по умолчанию
	flag.StringVar(&flagRunAddr, "a", defaultRunAddr, "address and port to run server")
	flag.StringVar(&flagLogLevel, "l", defaultLogLevel, "log level")
	flag.IntVar(&flagStoreInterval, "i", defaultStoreInterval, "interval in seconds to save metrics to file (0 means synchronous saving)")
	flag.StringVar(&flagFileStoragePath, "f", defaultFileStoragePath, "path to file with saved metrics")
	flag.BoolVar(&flagRestore, "r", defaultRestore, "load saved metrics from file on startup")
	flag.StringVar(&flagDatabaseDSN, "d", defaultDatabaseDSN, "database connection string")
	flag.StringVar(&flagHashKey, "k", defaultHashKey, "hash key")
	// парсим переданные серверу аргументы в зарегистрированные переменные
	flag.Parse()

	// для случаев, когда переменная окружения ADDRESS задана,
	// переопределим адрес запуска сервера,
	// даже если он был передан через аргумент командной строки
	if envRunAddr, ok := os.LookupEnv("ADDRESS"); ok {
		flagRunAddr = envRunAddr
	}
	if envLogLevel, ok := os.LookupEnv("LOG_LEVEL"); ok {
		flagLogLevel = envLogLevel
	}
	if envStoreInterval, ok := os.LookupEnv("STORE_INTERVAL"); ok {
		value, err := strconv.Atoi(envStoreInterval)
		if err == nil {
			flagStoreInterval = value
		}
	}
	if envFileStoragePath, ok := os.LookupEnv("FILE_STORAGE_PATH"); ok {
		flagFileStoragePath = envFileStoragePath
	}
	if envRestore, ok := os.LookupEnv("RESTORE"); ok {
		value, err := strconv.ParseBool(envRestore)
		if err == nil {
			flagRestore = value
		}
	}
	if envDatabaseDSN, ok := os.LookupEnv("DATABASE_DSN"); ok {
		flagDatabaseDSN = envDatabaseDSN
	}
	if envHashKey, ok := os.LookupEnv("KEY"); ok {
		flagHashKey = envHashKey
	}
}
