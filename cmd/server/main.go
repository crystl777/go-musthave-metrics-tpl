package main

import (
	"net/http"
	"strconv"
)

type MyHandler struct{}

type MemStorage struct {
	Gauge   map[string]float64
	Counter map[string]int64
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		Gauge:   make(map[string]float64),
		Counter: make(map[string]int64),
	}
}

func (m *MemStorage) setGauge(name string, value float64) {
	if m.Gauge == nil {
		m.Gauge = make(map[string]float64)
	}
	m.Gauge[name] = value
}

func (m *MemStorage) setCounter(name string, value int64) {
	if m.Counter == nil {
		m.Counter = make(map[string]int64)
	}
	m.Counter[name] = value
}

func (m *MemStorage) UpdateMetricsHandler(w http.ResponseWriter, r *http.Request) {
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
		m.Gauge[metricName] = v

	case "counter":
		v, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			http.Error(w, "invalid counter value", http.StatusBadRequest)
			return
		}
		m.Counter[metricName] += v
	default:
		http.Error(w, "invalid metric type", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}

func main() {
	memStorage := NewMemStorage()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /update/{type}/{name}/{value}", memStorage.UpdateMetricsHandler)

	http.ListenAndServe(":8080", mux)
}
