package agent

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/yukkat/go-metrics-api/internal/middleware"
	"github.com/yukkat/go-metrics-api/internal/model"
	"github.com/yukkat/go-metrics-api/internal/repository"
)

func checkBatchBody(t *testing.T, data []byte) {
	t.Helper()

	var batch model.MetricsBatch
	if err := json.Unmarshal(data, &batch); err != nil {
		t.Errorf("cannot decode batch: %v", err)
		return
	}
	if batch.ID == "" {
		t.Error("expected non-empty batch id")
	}
	if len(batch.Metrics) != 2 {
		t.Errorf("expected 2 metrics, got %d", len(batch.Metrics))
	}
}

func TestSendMetricsJSON(t *testing.T) {
	var mu sync.Mutex
	count := 0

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
		checkBatchBody(t, data)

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

func TestSendMetricsJSONRetryKeepsBatchID(t *testing.T) {
	var mu sync.Mutex
	bodies := make([]string, 0)
	attempt := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("cannot read request body: %v", err)
		}
		bodies = append(bodies, string(data))

		attempt++
		if attempt == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	oldDelays := retryDelays
	retryDelays = []time.Duration{0}
	defer func() { retryDelays = oldDelays }()

	storage := repository.NewMemStorage()
	storage.AddCounter("requests", 3)

	if err := SendMetricsJSON(server.Client(), server.URL, storage); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(bodies) != 2 {
		t.Fatalf("expected 2 attempts, got %d", len(bodies))
	}
	if bodies[0] != bodies[1] {
		t.Errorf("expected same body on retry, got %s and %s", bodies[0], bodies[1])
	}
}

func TestSendMetricsJSONGzip(t *testing.T) {
	var mu sync.Mutex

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
		checkBatchBody(t, data)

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
}
