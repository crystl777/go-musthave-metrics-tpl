package handler

import (
	"net/http"
	"strconv"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

type MetricsHandler struct {
	service *service.Metrics
}

func NewMetricsHandler(svc *service.Metrics) *MetricsHandler {
	return &MetricsHandler{service: svc}
}

func (h *MetricsHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ct := r.Header.Get("Content-Type")
	if ct != "text/plain" {
		http.Error(w, "unsupported content type", http.StatusBadRequest)
		return
	}

	metricType := r.PathValue("type")
	metricName := r.PathValue("name")
	metricValue := r.PathValue("value")

	switch metricType {
	case "gauge":
		v, err := strconv.ParseFloat(metricValue, 64)
		if err != nil {
			http.Error(w, "invalid gauge value", http.StatusBadRequest)
			return
		}
		err = h.service.UpdateGauge(metricName, v)
		if err != nil {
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
			return
		}
	default:
		http.Error(w, "invalid metric type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}
