package agent

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yukkat/go-metrics-api/internal/model"
)

func TestSplitMetrics(t *testing.T) {
	metrics := make([]model.Metrics, 5)
	for i := range metrics {
		metrics[i] = model.Metrics{ID: "metric"}
	}

	chunks := SplitMetrics(metrics, 2)

	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	if len(chunks[0]) != 2 || len(chunks[1]) != 2 || len(chunks[2]) != 1 {
		t.Errorf("unexpected chunk sizes: %d, %d, %d", len(chunks[0]), len(chunks[1]), len(chunks[2]))
	}
}

func TestSplitMetricsInvalidSize(t *testing.T) {
	metrics := make([]model.Metrics, 3)

	chunks := SplitMetrics(metrics, 0)

	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
}

func TestSplitMetricsEmpty(t *testing.T) {
	if chunks := SplitMetrics(nil, 10); len(chunks) != 0 {
		t.Fatalf("expected no chunks, got %d", len(chunks))
	}
}

func TestWorkerLimitsConcurrentRequests(t *testing.T) {
	const (
		rateLimit = 2
		jobsCount = 10
	)

	var current, max, total int32
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := atomic.AddInt32(&current, 1)
		mu.Lock()
		if cur > max {
			max = cur
		}
		mu.Unlock()

		atomic.AddInt32(&total, 1)
		time.Sleep(20 * time.Millisecond)

		atomic.AddInt32(&current, -1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	jobs := make(chan []model.Metrics)
	for i := 0; i < rateLimit; i++ {
		go RunWorker(server.Client(), server.URL, "", jobs)
	}

	value := 1.0
	for i := 0; i < jobsCount; i++ {
		jobs <- []model.Metrics{{ID: "metric", MType: model.Gauge, Value: &value}}
	}
	close(jobs)

	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt32(&total) < jobsCount && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	if got := atomic.LoadInt32(&total); got != jobsCount {
		t.Fatalf("expected %d requests, got %d", jobsCount, got)
	}

	mu.Lock()
	defer mu.Unlock()
	if max > rateLimit {
		t.Errorf("expected at most %d concurrent requests, got %d", rateLimit, max)
	}
}
