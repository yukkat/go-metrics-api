package main

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/handler"
	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/middleware"
	"github.com/yukkat/go-metrics-api/internal/repository"
	"github.com/yukkat/go-metrics-api/migrations"
)

func newServer() http.Handler {
	return newServerWithStorage(repository.NewMemStorage(), nil)
}

func newServerWithStorage(storage repository.Storage, db *sql.DB) http.Handler {
	return newServerWithKey(storage, db, "")
}

func newServerWithKey(storage repository.Storage, db *sql.DB, key string) http.Handler {
	updateHandler := handler.NewUpdateHandler(storage)
	updateHandlerJSON := handler.NewUpdateHandlerJSON(storage)
	updateHandlerBatch := handler.NewUpdateHandlerBatch(storage)
	valueHandler := handler.NewValueHandler(storage)
	valueHandlerJSON := handler.NewValueHandlerJSON(storage)
	allMetricsHandler := handler.NewAllMetricsHandler(storage)
	pingHandler := handler.NewPingHandler(db)

	r := chi.NewRouter()

	r.Use(logger.Handle)
	if (key != "") {
	    r.Use(middleware.HashMiddleware(key))
	}
	r.Use(middleware.GzipMiddleware)

	r.Get("/", allMetricsHandler.ServeHTTP)
	r.Get("/ping", pingHandler.ServeHTTP)
	r.Post("/update/{type}/{name}/{value}", updateHandler.ServeHTTP)
	r.Post("/update/", updateHandlerJSON.ServeHTTP)
	r.Post("/update", updateHandlerJSON.ServeHTTP)
	r.Post("/updates/", updateHandlerBatch.ServeHTTP)
	r.Post("/updates", updateHandlerBatch.ServeHTTP)
	r.Get("/value/{type}/{name}", valueHandler.ServeHTTP)
	r.Post("/value/", valueHandlerJSON.ServeHTTP)
	r.Post("/value", valueHandlerJSON.ServeHTTP)

	return r
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func newStorage(ctx context.Context) (repository.Storage, *sql.DB) {
	if flagDatabaseDSN != "" {
		db, err := openDB(flagDatabaseDSN)
		if err != nil {
			logger.Log.Error("failed to open database", zap.Error(err))
			return newFallbackStorage(ctx), nil
		}

		if err := migrations.Run(db); err != nil {
			logger.Log.Error("failed to apply migrations", zap.Error(err))
			_ = db.Close()
			return newFallbackStorage(ctx), nil
		}

		return repository.NewDBStorage(db), db
	}

	return newFallbackStorage(ctx), nil
}

func newFallbackStorage(ctx context.Context) repository.Storage {
	storage := repository.NewMemStorage()
	if flagFileStoragePath == "" {
		return storage
	}

	if flagRestore {
		if err := storage.LoadFromFile(flagFileStoragePath); err != nil {
			logger.Log.Error("failed to load metrics", zap.Error(err))
		}
	}

	if flagStoreInterval <= 0 {
		storage.ConfigureFileStorage(flagFileStoragePath, true)
	} else {
		startSaveTicker(ctx, storage, flagFileStoragePath, flagStoreInterval)
	}

	return storage
}

func startSaveTicker(
	ctx context.Context,
	storage *repository.MemStorage,
	path string,
	interval int,
) {
	if path == "" || interval <= 0 {
		return
	}

	ticker := time.NewTicker(time.Duration(interval) * time.Second)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := storage.SaveToFile(path); err != nil {
					logger.Log.Error("failed to save metrics", zap.Error(err))
				}
			}
		}
	}()
}

func main() {
	parseFlags()

	if err := logger.Initialize(flagLogLevel); err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	storage, db := newStorage(ctx)
	if db != nil {
		defer db.Close()
	}

	server := newServerWithKey(storage, db, flagHashKey)

	if err := http.ListenAndServe(flagRunAddr, server); err != nil {
		panic(err)
	}
}
