package agent

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/yukkat/go-metrics-api/internal/middleware"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

const batchBody = `[{"id":"temperature","type":"gauge","value":10.5},{"id":"requests","type":"counter","delta":3}]`

func TestSendMetricsJSON(t *testing.T) {
	var mu sync.Mutex
	count := 0
	body := ""

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		count++
		if r.Method != http.MethodPost {
			t.Errorf("expected method POST, got %s", r.Method)
		}
		if r.URL.Path != "/updates/" {
			t.Errorf("expected path /updates/, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected content type application/json, got %s", r.Header.Get("Content-Type"))
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("cannot read request body: %v", err)
		}
		body = string(data)

		var metrics []model.Metrics
		if err := json.Unmarshal(data, &metrics); err != nil {
			t.Errorf("cannot decode metrics: %v", err)
		}
		if len(metrics) != 2 {
			t.Errorf("expected 2 metrics, got %d", len(metrics))
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	storage := repository.NewMemStorage()
	storage.SetGauge("temperature", 10.5)
	storage.AddCounter("requests", 3)

	if err := SendMetricsJSON(server.Client(), server.URL, storage); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if count != 1 {
		t.Fatalf("expected 1 request, got %d", count)
	}
	if body != batchBody {
		t.Errorf("expected body %s, got %s", batchBody, body)
	}
}

func TestSendMetricsJSONEmptyStorage(t *testing.T) {
	var mu sync.Mutex
	count := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		count++
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	storage := repository.NewMemStorage()

	if err := SendMetricsJSON(server.Client(), server.URL, storage); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if count != 0 {
		t.Errorf("expected 0 requests, got %d", count)
	}
}

func TestSendMetricsJSONServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	storage := repository.NewMemStorage()
	storage.SetGauge("temperature", 10.5)

	if err := SendMetricsJSON(server.Client(), server.URL, storage); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestSendMetricsJSONGzip(t *testing.T) {
	var mu sync.Mutex
	body := ""

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if r.Header.Get("Content-Encoding") != "gzip" {
			t.Errorf("expected gzip encoding, got %q", r.Header.Get("Content-Encoding"))
		}

		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Errorf("cannot create gzip reader: %v", err)
			return
		}
		defer zr.Close()

		data, err := io.ReadAll(zr)
		if err != nil {
			t.Errorf("cannot read request body: %v", err)
		}
		body = string(data)

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := &http.Client{Transport: &middleware.GzipTransport{Transport: server.Client().Transport}}

	storage := repository.NewMemStorage()
	storage.SetGauge("temperature", 10.5)
	storage.AddCounter("requests", 3)

	if err := SendMetricsJSON(client, server.URL, storage); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if body != batchBody {
		t.Errorf("expected body %s, got %s", batchBody, body)
	}
}
