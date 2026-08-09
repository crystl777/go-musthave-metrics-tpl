package handler

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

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
			http.Error(w, err.Error(), http.StatusInternalServerError)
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
			http.Error(w, err.Error(), http.StatusInternalServerError)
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

func (h *MetricsHandler) List(w http.ResponseWriter, r *http.Request) {
	items := h.service.ListAll()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := metricsPageTmpl.Execute(w, items); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
