package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

type failingStorage struct {
	*repository.MemStorage
}

func (f *failingStorage) SetGauge(string, float64) error {
	return errors.New("storage is unavailable")
}

func (f *failingStorage) AddCounter(string, int64) error {
	return errors.New("storage is unavailable")
}

func TestUpdateHandler(t *testing.T) {
	storage := repository.NewMemStorage()
	handler := NewUpdateHandler(storage)

	r := chi.NewRouter()
	r.Post("/update/{type}/{name}/{value}", handler.ServeHTTP)

	tests := []struct {
		name   string
		method string
		path   string
		status int
	}{
		{
			name:   "gauge",
			method: http.MethodPost,
			path:   "/update/gauge/temperature/25.5",
			status: http.StatusOK,
		},
		{
			name:   "counter",
			method: http.MethodPost,
			path:   "/update/counter/requests/10",
			status: http.StatusOK,
		},
		{
			name:   "wrong method",
			method: http.MethodGet,
			path:   "/update/gauge/temperature/25.5",
			status: http.StatusMethodNotAllowed,
		},
		{
			name:   "invalid gauge value",
			method: http.MethodPost,
			path:   "/update/gauge/temperature/hello",
			status: http.StatusBadRequest,
		},
		{
			name:   "invalid path",
			method: http.MethodPost,
			path:   "/something/gauge/temperature/25.5",
			status: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, nil)
			res := httptest.NewRecorder()

			r.ServeHTTP(res, req)

			if res.Code != test.status {
				t.Errorf("expected status %d, got %d", test.status, res.Code)
			}
		})
	}
}

func TestUpdateHandlerStorageError(t *testing.T) {
	handler := NewUpdateHandler(&failingStorage{MemStorage: repository.NewMemStorage()})

	r := chi.NewRouter()
	r.Post("/update/{type}/{name}/{value}", handler.ServeHTTP)

	paths := []string{
		"/update/gauge/temperature/25.5",
		"/update/counter/requests/10",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, nil)
			res := httptest.NewRecorder()

			r.ServeHTTP(res, req)

			if res.Code != http.StatusInternalServerError {
				t.Errorf("expected status %d, got %d", http.StatusInternalServerError, res.Code)
			}
		})
	}
}
