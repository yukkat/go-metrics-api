package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/yukkat/go-metrics-api/internal/logger"
	"github.com/yukkat/go-metrics-api/internal/model"
)

var dbRetryDelays = []time.Duration{time.Second, 3 * time.Second, 5 * time.Second}

type DBStorage struct {
	db *sql.DB
}

func NewDBStorage(db *sql.DB) *DBStorage {
	return &DBStorage{db: db}
}

func withRetry(operation func() error) error {
	err := operation()
	for _, delay := range dbRetryDelays {
		if err == nil || !isRetriableDBError(err) {
			return err
		}

		time.Sleep(delay)
		err = operation()
	}

	return err
}

func postgresErrorCode(err error) (string, bool) {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return string(pqErr.Code), true
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code, true
	}

	return "", false
}

func isRetriableDBError(err error) bool {
	code, ok := postgresErrorCode(err)
	return ok && pgerrcode.IsConnectionException(code)
}

func (s *DBStorage) SetGauge(name string, value float64) error {
	err := withRetry(func() error {
		_, err := s.db.Exec(
			`INSERT INTO gauges (name, value) VALUES ($1, $2)
			 ON CONFLICT (name) DO UPDATE SET value = EXCLUDED.value`,
			name, value,
		)
		return err
	})
	if err != nil {
		logger.Log.Error("failed to set gauge", zap.String("name", name), zap.Error(err))
	}

	return err
}

func (s *DBStorage) AddCounter(name string, value int64) error {
	err := withRetry(func() error {
		_, err := s.db.Exec(
			`INSERT INTO counters (name, value) VALUES ($1, $2)
			 ON CONFLICT (name) DO UPDATE SET value = counters.value + EXCLUDED.value`,
			name, value,
		)
		return err
	})
	if err != nil {
		logger.Log.Error("failed to add counter", zap.String("name", name), zap.Error(err))
	}

	return err
}

func (s *DBStorage) UpdateMetrics(metrics []model.Metrics) error {
	err := withRetry(func() error {
		return s.updateMetricsOnce(metrics)
	})
	if err != nil {
		logger.Log.Error("failed to update metrics", zap.Error(err))
		return err
	}
	return nil
}

func (s *DBStorage) updateMetricsOnce(metrics []model.Metrics) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, metric := range metrics {
		switch metric.MType {
		case model.Gauge:
			if metric.Value == nil {
				continue
			}
			_, err = tx.Exec(
				`INSERT INTO gauges (name, value) VALUES ($1, $2)
				 ON CONFLICT (name) DO UPDATE SET value = EXCLUDED.value`,
				metric.ID, *metric.Value,
			)
		case model.Counter:
			if metric.Delta == nil {
				continue
			}
			_, err = tx.Exec(
				`INSERT INTO counters (name, value) VALUES ($1, $2)
				 ON CONFLICT (name) DO UPDATE SET value = counters.value + EXCLUDED.value`,
				metric.ID, *metric.Delta,
			)
		default:
			continue
		}
		if err != nil {
			return fmt.Errorf("update metric %s: %w", metric.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (s *DBStorage) GetAll() []Metric {
	gauges := s.GetAllGauges()
	counters := s.GetAllCounters()

	metrics := make([]Metric, 0, len(gauges)+len(counters))
	metrics = append(metrics, gauges...)
	metrics = append(metrics, counters...)

	return metrics
}

func (s *DBStorage) GetAllGauges() []Metric {
	metrics := make([]Metric, 0)
	err := withRetry(func() error {
		rows, err := s.db.Query(`SELECT name, value FROM gauges ORDER BY name`)
		if err != nil {
			return fmt.Errorf("query gauges: %w", err)
		}
		defer rows.Close()

		result := make([]Metric, 0)
		for rows.Next() {
			var name string
			var value float64
			if err := rows.Scan(&name, &value); err != nil {
				return fmt.Errorf("scan gauge: %w", err)
			}

			result = append(result, Metric{
				Name:  name,
				Value: strconv.FormatFloat(value, 'f', -1, 64),
			})
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read gauges: %w", err)
		}

		metrics = result
		return nil
	})
	if err != nil {
		logger.Log.Error("failed to get gauges", zap.Error(err))
	}

	return metrics
}

func (s *DBStorage) GetAllCounters() []Metric {
	metrics := make([]Metric, 0)
	err := withRetry(func() error {
		rows, err := s.db.Query(`SELECT name, value FROM counters ORDER BY name`)
		if err != nil {
			return fmt.Errorf("query counters: %w", err)
		}
		defer rows.Close()

		result := make([]Metric, 0)
		for rows.Next() {
			var name string
			var value int64
			if err := rows.Scan(&name, &value); err != nil {
				return fmt.Errorf("scan counter: %w", err)
			}

			result = append(result, Metric{
				Name:  name,
				Value: strconv.FormatInt(value, 10),
			})
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read counters: %w", err)
		}

		metrics = result
		return nil
	})
	if err != nil {
		logger.Log.Error("failed to get counters", zap.Error(err))
	}

	return metrics
}

func (s *DBStorage) GetGauge(name string) (float64, bool) {
	var value float64
	err := withRetry(func() error {
		err := s.db.QueryRow(`SELECT value FROM gauges WHERE name = $1`, name).Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err != nil {
			return fmt.Errorf("get gauge: %w", err)
		}

		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false
	}
	if err != nil {
		logger.Log.Error("failed to get gauge", zap.String("name", name), zap.Error(err))
		return 0, false
	}

	return value, true
}

func (s *DBStorage) GetCounter(name string) (int64, bool) {
	var value int64
	err := withRetry(func() error {
		err := s.db.QueryRow(`SELECT value FROM counters WHERE name = $1`, name).Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err != nil {
			return fmt.Errorf("get counter: %w", err)
		}

		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false
	}
	if err != nil {
		logger.Log.Error("failed to get counter", zap.String("name", name), zap.Error(err))
		return 0, false
	}

	return value, true
}
