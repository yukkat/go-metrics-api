package agent

import (
	"testing"

	"github.com/yukkat/go-metrics-api/internal/repository"
)

func TestCollectSystemMetrics(t *testing.T) {
	storage := repository.NewMemStorage()

	CollectSystemMetrics(storage)

	if _, ok := storage.GetGauge("TotalMemory"); !ok {
		t.Error("expected gauge TotalMemory, not found")
	}

	if _, ok := storage.GetGauge("FreeMemory"); !ok {
		t.Error("expected gauge FreeMemory, not found")
	}

	if _, ok := storage.GetGauge("CPUutilization1"); !ok {
		t.Error("expected gauge CPUutilization1, not found")
	}
}
