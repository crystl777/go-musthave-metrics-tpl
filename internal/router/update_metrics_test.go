package router

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestGzipRoutes(t *testing.T) {
	storage := repository.NewMemStorage()
	h := handler.NewMetricsHandler(service.NewMetrics(storage))
	r := NewMetricsRouter(*h)

	gaugeValue := 1.5
	plain, err := json.Marshal(models.Metrics{ID: "Alloc", MType: models.Gauge, Value: &gaugeValue})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write(plain); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/update", &gzBuf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("gzip POST /update status = %d, want 200", rr.Code)
	}

	getBody, err := json.Marshal(models.Metrics{ID: "Alloc", MType: models.Gauge})
	if err != nil {
		t.Fatalf("marshal get body: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/value", bytes.NewReader(getBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Encoding", "gzip")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /value status = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if ce := rr.Header().Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", ce)
	}
	zr, err := gzip.NewReader(rr.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer zr.Close()
	decoded, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("read gzip body: %v", err)
	}
	var got models.Metrics
	if err := json.Unmarshal(decoded, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Value == nil || *got.Value != 1.5 {
		t.Fatalf("value = %v, want 1.5", got.Value)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
	if ce := rr.Header().Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("GET / Content-Encoding = %q, want gzip", ce)
	}
}
