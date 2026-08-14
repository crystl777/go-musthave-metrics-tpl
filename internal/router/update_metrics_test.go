package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func TestJSONRoutes(t *testing.T) {
	storage := repository.NewMemStorage()
	h := handler.NewMetricsHandler(service.NewMetrics(storage))
	r := NewMetricsRouter(*h)

	gaugeValue := 1.5
	body, err := json.Marshal(models.Metrics{ID: "Alloc", MType: models.Gauge, Value: &gaugeValue})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}

	for _, path := range []string{"/update", "/update/"} {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("POST %s status = %d, want %d", path, rr.Code, http.StatusOK)
		}
	}

	getBody, err := json.Marshal(models.Metrics{ID: "Alloc", MType: models.Gauge})
	if err != nil {
		t.Fatalf("marshal get body: %v", err)
	}
	for _, path := range []string{"/value", "/value/"} {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(getBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("POST %s status = %d, want %d", path, rr.Code, http.StatusOK)
		}
	}
}
