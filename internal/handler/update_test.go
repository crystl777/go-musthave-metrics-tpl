package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
	"github.com/go-chi/chi/v5"
)

func newTestHandler() (*MetricsHandler, *repository.MemStorage) {
	storage := repository.NewMemStorage()
	return NewMetricsHandler(service.NewMetrics(storage)), storage
}

func requestWithParams(method, target string, params map[string]string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	rctx := chi.NewRouteContext()
	for key, value := range params {
		rctx.URLParams.Add(key, value)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name       string
		params     map[string]string
		wantStatus int
		check      func(t *testing.T, storage *repository.MemStorage)
	}{
		{
			name: "valid gauge",
			params: map[string]string{
				"type":  "gauge",
				"name":  "Alloc",
				"value": "16.5",
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, storage *repository.MemStorage) {
				t.Helper()
				gauge, ok := storage.GetGauge("Alloc")
				if !ok {
					t.Fatal("GetGauge(Alloc): not found")
				}
				if gauge != 16.5 {
					t.Errorf("GetGauge(Alloc) = %v, want 16.5", gauge)
				}
			},
		},
		{
			name: "invalid gauge value",
			params: map[string]string{
				"type":  "gauge",
				"name":  "Alloc",
				"value": "abc",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "valid counter",
			params: map[string]string{
				"type":  "counter",
				"name":  "PollCount",
				"value": "3",
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, storage *repository.MemStorage) {
				t.Helper()
				counter, ok := storage.GetCounter("PollCount")
				if !ok {
					t.Fatal("GetCounter(PollCount): not found")
				}
				if counter != 3 {
					t.Errorf("GetCounter(PollCount) = %v, want 3", counter)
				}
			},
		},
		{
			name: "invalid counter value",
			params: map[string]string{
				"type":  "counter",
				"name":  "PollCount",
				"value": "1.5",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid metric type",
			params: map[string]string{
				"type":  "unknown",
				"name":  "Alloc",
				"value": "1",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, storage := newTestHandler()
			req := requestWithParams(http.MethodPost, "/update/"+tt.params["type"]+"/"+tt.params["name"]+"/"+tt.params["value"], tt.params)
			rr := httptest.NewRecorder()

			h.Update(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			if tt.check != nil {
				tt.check(t, storage)
			}
		})
	}
}

func TestGetAccumulated(t *testing.T) {
	h, storage := newTestHandler()
	storage.UpdateGauge("Alloc", 42.5)
	storage.UpdateCounter("PollCount", 7)

	tests := []struct {
		name       string
		params     map[string]string
		wantStatus int
		wantBody   string
	}{
		{
			name: "existing gauge",
			params: map[string]string{
				"type": "gauge",
				"name": "Alloc",
			},
			wantStatus: http.StatusOK,
			wantBody:   "42.5",
		},
		{
			name: "existing counter",
			params: map[string]string{
				"type": "counter",
				"name": "PollCount",
			},
			wantStatus: http.StatusOK,
			wantBody:   "7",
		},
		{
			name: "not found",
			params: map[string]string{
				"type": "gauge",
				"name": "Missing",
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "invalid type",
			params: map[string]string{
				"type": "unknown",
				"name": "Alloc",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := requestWithParams(http.MethodGet, "/value/"+tt.params["type"]+"/"+tt.params["name"], tt.params)
			rr := httptest.NewRecorder()

			h.GetAccumulated(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && rr.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rr.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestList(t *testing.T) {
	h, storage := newTestHandler()
	storage.UpdateGauge("Alloc", 16.5)
	storage.UpdateCounter("PollCount", 3)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	ct := rr.Header().Get("Content-Type")
	if ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", ct)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Alloc") || !strings.Contains(body, "16.5") {
		t.Errorf("body missing gauge Alloc: %q", body)
	}
	if !strings.Contains(body, "PollCount") || !strings.Contains(body, "3") {
		t.Errorf("body missing counter PollCount: %q", body)
	}
}
