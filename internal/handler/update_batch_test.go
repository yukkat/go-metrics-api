package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yukkat/go-metrics-api/internal/repository"
)

func TestUpdateHandlerBatch(t *testing.T) {
	storage := repository.NewMemStorage()
	storage.AddCounter("requests", 5)
	handler := NewUpdateHandlerBatch(storage)

	body := `[
		{"id":"temperature","type":"gauge","value":25.5},
		{"id":"Alloc","type":"gauge","value":0},
		{"id":"requests","type":"counter","delta":10},
		{"id":"requests","type":"counter","delta":3}
	]`
	req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
	if contentType := res.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("expected content type application/json, got %q", contentType)
	}

	value, ok := storage.GetGauge("temperature")
	if !ok || value != 25.5 {
		t.Errorf("expected gauge 25.5, got %v (found %t)", value, ok)
	}

	value, ok = storage.GetGauge("Alloc")
	if !ok || value != 0 {
		t.Errorf("expected gauge 0, got %v (found %t)", value, ok)
	}

	counter, ok := storage.GetCounter("requests")
	if !ok || counter != 18 {
		t.Errorf("expected counter 18, got %d (found %t)", counter, ok)
	}
}

func TestUpdateHandlerBatchIdempotency(t *testing.T) {
	storage := repository.NewMemStorage()
	handler := NewUpdateHandlerBatch(storage)

	body := `{"id":"batch-1","metrics":[{"id":"requests","type":"counter","delta":3}]}`

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
		res := httptest.NewRecorder()

		handler.ServeHTTP(res, req)

		if res.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
		}
	}

	if counter, _ := storage.GetCounter("requests"); counter != 3 {
		t.Errorf("expected counter 3, got %d", counter)
	}

	body = `{"id":"batch-2","metrics":[{"id":"requests","type":"counter","delta":3}]}`
	req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
	if counter, _ := storage.GetCounter("requests"); counter != 6 {
		t.Errorf("expected counter 6, got %d", counter)
	}
}

func TestUpdateHandlerBatchEmpty(t *testing.T) {
	storage := repository.NewMemStorage()
	storage.AddCounter("requests", 5)
	handler := NewUpdateHandlerBatch(storage)

	tests := []string{"[]", "null"}

	for _, body := range tests {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
			res := httptest.NewRecorder()

			handler.ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
			}
			if counter, _ := storage.GetCounter("requests"); counter != 5 {
				t.Errorf("expected counter 5, got %d", counter)
			}
		})
	}
}

func TestUpdateHandlerBatchInvalidBody(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `[{"id":"temperature",`},
		{name: "empty body", body: ``},
		{name: "single metric", body: `{"id":"temperature","type":"gauge","value":25.5}`},
		{name: "gauge without value", body: `[{"id":"temperature","type":"gauge"}]`},
		{name: "counter without delta", body: `[{"id":"requests","type":"counter"}]`},
		{name: "unknown type", body: `[{"id":"temperature","type":"unknown","value":25.5}]`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := repository.NewMemStorage()
			handler := NewUpdateHandlerBatch(storage)

			req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(test.body))
			res := httptest.NewRecorder()

			handler.ServeHTTP(res, req)

			if res.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, res.Code)
			}
			if _, ok := storage.GetGauge("temperature"); ok {
				t.Error("expected gauge not to be set")
			}
		})
	}
}

func TestUpdateHandlerBatchDoesNotApplyInvalidBatch(t *testing.T) {
	storage := repository.NewMemStorage()
	handler := NewUpdateHandlerBatch(storage)

	body := `[
		{"id":"temperature","type":"gauge","value":25.5},
		{"id":"requests","type":"counter"}
	]`
	req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, res.Code)
	}
	if _, ok := storage.GetGauge("temperature"); ok {
		t.Error("expected gauge not to be set")
	}
}
