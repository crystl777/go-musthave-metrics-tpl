package handler

import (
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
	"github.com/go-chi/chi/v5"
)

var metricsPageTmpl = template.Must(template.New("metrics").Parse(`<!DOCTYPE html>
<html>
<head><title>Metrics</title></head>
<body>
<h1>Metrics</h1>
<ul>
{{range .}}
<li>{{.Name}}: {{.Value}}</li>
{{end}}
</ul>
</body>
</html>`))

type MetricsHandler struct {
	service *service.Metrics
}

func NewMetricsHandler(svc *service.Metrics) *MetricsHandler {
	return &MetricsHandler{service: svc}
}

func (h *MetricsHandler) Update(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")
	metricValue := chi.URLParam(r, "value")

	switch metricType {
	case "gauge":
		v, err := strconv.ParseFloat(metricValue, 64)
		if err != nil {
			http.Error(w, "invalid gauge value", http.StatusBadRequest)
			return
		}
		err = h.service.UpdateGauge(metricName, v)
		if err != nil {
			writeInternalError(w, err)
			return
		}

	case "counter":
		v, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			http.Error(w, "invalid counter value", http.StatusBadRequest)
			return
		}
		err = h.service.UpdateCounter(metricName, v)
		if err != nil {
			writeInternalError(w, err)
			return
		}
	default:
		http.Error(w, "invalid metric type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}

func (h *MetricsHandler) GetAccumulated(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")

	gauge, counter, err := h.service.GetAccumulated(metricType, metricName)
	if errors.Is(err, service.ErrNotFound) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	switch metricType {
	case "gauge":
		w.Write([]byte(strconv.FormatFloat(gauge, 'f', -1, 64)))
	case "counter":
		w.Write([]byte(strconv.FormatInt(counter, 10)))
	}
}

func (h *MetricsHandler) UpdateJSON(w http.ResponseWriter, r *http.Request) {
	var m models.Metrics
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	updated, err := h.service.UpdateMetric(m)
	if err != nil {
		writeMetricError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *MetricsHandler) ValueJSON(w http.ResponseWriter, r *http.Request) {
	var m models.Metrics
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	got, err := h.service.GetMetric(m)
	if err != nil {
		writeMetricError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func writeMetricError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, service.ErrInvalidType),
		errors.Is(err, service.ErrInvalidID),
		errors.Is(err, service.ErrInvalidValue):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		writeInternalError(w, err)
	}
}

func writeInternalError(w http.ResponseWriter, err error) {
	slog.Error("internal server error", "err", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func (h *MetricsHandler) List(w http.ResponseWriter, r *http.Request) {
	items := h.service.ListAll()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := metricsPageTmpl.Execute(w, items); err != nil {
		writeInternalError(w, err)
	}
}
