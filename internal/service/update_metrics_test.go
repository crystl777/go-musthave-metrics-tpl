package service

import (
	"testing"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
)

func TestUpdateGauge(t *testing.T) {
	storage := repository.NewMemStorage()
	metrics := NewMetrics(storage)
	err := metrics.UpdateGauge("Alloc", 16.5)
	if err != nil {
		t.Fatalf("UpdateGauge returned error: %v", err)
	}
	if gauge := storage.Gauge["Alloc"]; gauge != 16.5 {
		t.Errorf("Gauge[Alloc] = %v, want 16.5", gauge)
	}
}
func TestUpdateCounter(t *testing.T) {
	storage := repository.NewMemStorage()
	metrics := NewMetrics(storage)
	if err := metrics.UpdateCounter("PollCount", 2); err != nil {
		t.Fatalf("UpdateCounter returned error: %v", err)
	}
	if err := metrics.UpdateCounter("PollCount", 3); err != nil {
		t.Fatalf("UpdateCounter returned error: %v", err)
	}
	if counter := storage.Counter["PollCount"]; counter != 5 {
		t.Errorf("Counter[PollCount] = %v, need 5", counter)
	}
}
