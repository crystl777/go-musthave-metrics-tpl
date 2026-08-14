package service

import (
	"testing"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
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

func TestUpdateMetricAndGetMetric(t *testing.T) {
	storage := repository.NewMemStorage()
	metrics := NewMetrics(storage)

	gaugeValue := 16.5
	updated, err := metrics.UpdateMetric(models.Metrics{ID: "Alloc", MType: models.Gauge, Value: &gaugeValue})
	if err != nil {
		t.Fatalf("UpdateMetric gauge returned error: %v", err)
	}
	if updated.Value == nil || *updated.Value != 16.5 {
		t.Errorf("UpdateMetric gauge value = %v, want 16.5", updated.Value)
	}

	got, err := metrics.GetMetric(models.Metrics{ID: "Alloc", MType: models.Gauge})
	if err != nil {
		t.Fatalf("GetMetric gauge returned error: %v", err)
	}
	if got.Value == nil || *got.Value != 16.5 {
		t.Errorf("GetMetric gauge = %v, want 16.5", got.Value)
	}

	var d1, d2 int64 = 2, 3
	if _, err := metrics.UpdateMetric(models.Metrics{ID: "PollCount", MType: models.Counter, Delta: &d1}); err != nil {
		t.Fatalf("UpdateMetric counter returned error: %v", err)
	}
	updated, err = metrics.UpdateMetric(models.Metrics{ID: "PollCount", MType: models.Counter, Delta: &d2})
	if err != nil {
		t.Fatalf("UpdateMetric counter returned error: %v", err)
	}
	if updated.Delta == nil || *updated.Delta != 5 {
		t.Errorf("UpdateMetric counter delta = %v, want 5", updated.Delta)
	}

	got, err = metrics.GetMetric(models.Metrics{ID: "PollCount", MType: models.Counter})
	if err != nil {
		t.Fatalf("GetMetric counter returned error: %v", err)
	}
	if got.Delta == nil || *got.Delta != 5 {
		t.Errorf("GetMetric counter = %v, want 5", got.Delta)
	}

	if _, err := metrics.UpdateMetric(models.Metrics{ID: "", MType: models.Gauge, Value: &gaugeValue}); err == nil {
		t.Error("UpdateMetric empty id: expected error")
	}
	if _, err := metrics.UpdateMetric(models.Metrics{ID: "Alloc", MType: models.Gauge}); err == nil {
		t.Error("UpdateMetric missing gauge value: expected error")
	}
	if _, err := metrics.GetMetric(models.Metrics{ID: "Missing", MType: models.Gauge}); err == nil {
		t.Error("GetMetric missing: expected error")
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
