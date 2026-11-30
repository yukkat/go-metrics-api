package repository

import (
	"testing"

	"github.com/yukkat/go-metrics-api/internal/model"
)

func TestSetGauge(t *testing.T) {
	storage := NewMemStorage()

	storage.SetGauge("Alloc", 25.5)

	if storage.gauges["Alloc"] != 25.5 {
		t.Errorf("expected 25.5, got %v", storage.gauges["Alloc"])
	}
}

func TestAddCounter(t *testing.T) {
	storage := NewMemStorage()

	storage.AddCounter("requests", 10)

	if storage.counters["requests"] != 10 {
		t.Errorf("expected 10, got %v", storage.counters["requests"])
	}

	storage.AddCounter("requests", 5)

	if storage.counters["requests"] != 15 {
		t.Errorf("expected 15, got %v", storage.counters["requests"])
	}
}

func TestGetGauge(t *testing.T) {
	storage := NewMemStorage()
	storage.SetGauge("Alloc", 25.5)

	value, ok := storage.GetGauge("Alloc")
	if !ok {
		t.Error("expected gauge to be found")
	}

	if value != 25.5 {
		t.Errorf("expected 25.5, got %v", value)
	}
}

func TestGetGaugeMissing(t *testing.T) {
	storage := NewMemStorage()

	_, ok := storage.GetGauge("nosuch")

	if ok {
		t.Error("expected gauge not to be found")
	}
}

func TestGetCounter(t *testing.T) {
	storage := NewMemStorage()
	storage.AddCounter("requests", 10)

	value, ok := storage.GetCounter("requests")
	if !ok {
		t.Error("expected counter to be found")
	}

	if value != 10 {
		t.Errorf("expected 10, got %v", value)
	}
}

func TestGetCounterMissing(t *testing.T) {
	storage := NewMemStorage()

	_, ok := storage.GetCounter("nosuch")

	if ok {
		t.Error("expected counter not to be found")
	}
}

func TestGetAll(t *testing.T) {
	storage := NewMemStorage()
	storage.SetGauge("Alloc", 25.5)
	storage.AddCounter("requests", 10)

	metrics := storage.GetAll()

	if len(metrics) != 2 {
		t.Errorf("expected 2 metrics, got %d", len(metrics))
	}
}

func TestGetAllEmpty(t *testing.T) {
	storage := NewMemStorage()

	metrics := storage.GetAll()

	if len(metrics) != 0 {
		t.Errorf("expected 0 metrics, got %d", len(metrics))
	}
}

func TestSaveAndLoadFromFile(t *testing.T) {
	path := t.TempDir() + "/metrics.json"

	storage := NewMemStorage()
	storage.SetGauge("Alloc", 25.5)
	storage.AddCounter("requests", 10)

	if err := storage.SaveToFile(path); err != nil {
		t.Fatalf("cannot save metrics: %v", err)
	}

	restored := NewMemStorage()
	if err := restored.LoadFromFile(path); err != nil {
		t.Fatalf("cannot load metrics: %v", err)
	}

	value, ok := restored.GetGauge("Alloc")
	if !ok {
		t.Fatal("expected gauge Alloc to be loaded")
	}
	if value != 25.5 {
		t.Errorf("expected gauge 25.5, got %v", value)
	}

	counter, ok := restored.GetCounter("requests")
	if !ok {
		t.Fatal("expected counter requests to be loaded")
	}
	if counter != 10 {
		t.Errorf("expected counter 10, got %v", counter)
	}
}

func TestUpdateMetrics(t *testing.T) {
	storage := NewMemStorage()
	storage.AddCounter("requests", 5)

	value := 25.5
	delta := int64(10)
	storage.UpdateMetrics([]model.Metrics{
		{ID: "temperature", MType: model.Gauge, Value: &value},
		{ID: "requests", MType: model.Counter, Delta: &delta},
	})

	if got, ok := storage.GetGauge("temperature"); !ok || got != value {
		t.Errorf("expected gauge %v, got %v (found %t)", value, got, ok)
	}
	if got, ok := storage.GetCounter("requests"); !ok || got != 15 {
		t.Errorf("expected counter 15, got %d (found %t)", got, ok)
	}
}

func TestUpdateMetricsSavesToFile(t *testing.T) {
	path := t.TempDir() + "/metrics.json"

	storage := NewMemStorage()
	storage.ConfigureFileStorage(path, true)

	value := 25.5
	delta := int64(10)
	storage.UpdateMetrics([]model.Metrics{
		{ID: "temperature", MType: model.Gauge, Value: &value},
		{ID: "requests", MType: model.Counter, Delta: &delta},
	})

	restored := NewMemStorage()
	if err := restored.LoadFromFile(path); err != nil {
		t.Fatalf("cannot load metrics: %v", err)
	}

	if got, ok := restored.GetGauge("temperature"); !ok || got != value {
		t.Errorf("expected gauge %v, got %v (found %t)", value, got, ok)
	}
	if got, ok := restored.GetCounter("requests"); !ok || got != delta {
		t.Errorf("expected counter %d, got %d (found %t)", delta, got, ok)
	}
}

func TestSyncSaveAfterUpdate(t *testing.T) {
	path := t.TempDir() + "/metrics.json"

	storage := NewMemStorage()
	storage.ConfigureFileStorage(path, true)
	storage.SetGauge("temperature", 25.5)

	restored := NewMemStorage()
	if err := restored.LoadFromFile(path); err != nil {
		t.Fatalf("cannot load metrics: %v", err)
	}

	value, ok := restored.GetGauge("temperature")
	if !ok {
		t.Fatal("expected gauge temperature to be saved")
	}
	if value != 25.5 {
		t.Errorf("expected gauge 25.5, got %v", value)
	}
}
