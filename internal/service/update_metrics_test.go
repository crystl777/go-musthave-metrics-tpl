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
	gauge, ok := storage.GetGauge("Alloc")
	if !ok {
		t.Fatal("GetGauge(Alloc): not found")
	}
	if gauge != 16.5 {
		t.Errorf("GetGauge(Alloc) = %v, want 16.5", gauge)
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
	counter, ok := storage.GetCounter("PollCount")
	if !ok {
		t.Fatal("GetCounter(PollCount): not found")
	}
	if counter != 5 {
		t.Errorf("GetCounter(PollCount) = %v, need 5", counter)
	}
}

func TestListAll(t *testing.T) {
	storage := repository.NewMemStorage()
	metrics := NewMetrics(storage)
	_ = metrics.UpdateGauge("Alloc", 16.5)
	_ = metrics.UpdateCounter("PollCount", 3)

	items := metrics.ListAll()
	got := make(map[string]string, len(items))
	for _, item := range items {
		got[item.Name] = item.Value
	}
	if got["Alloc"] != "16.5" {
		t.Errorf("Alloc = %q, want 16.5", got["Alloc"])
	}
	if got["PollCount"] != "3" {
		t.Errorf("PollCount = %q, want 3", got["PollCount"])
	}
}
