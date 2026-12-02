package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/logger"
)

type PingHandler struct {
	db *sql.DB
}

func NewPingHandler(db *sql.DB) *PingHandler {
	return &PingHandler{db: db}
}

func (h *PingHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	if h.db == nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), time.Second)
	defer cancel()

	start := time.Now()
	err := h.db.PingContext(ctx)
	duration := time.Since(start)
	stats := h.db.Stats()

	logger.Log.Debug("database ping",
		zap.Duration("duration", duration),
		zap.Error(err),
		zap.Int("open_connections", stats.OpenConnections),
		zap.Int("in_use", stats.InUse),
		zap.Int("idle", stats.Idle),
		zap.Int64("wait_count", stats.WaitCount),
		zap.Duration("wait_duration", stats.WaitDuration),
	)

	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
}
