package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/url"
	"runtime"
	"sync"
	"time"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
)

type Agent struct {
	client         *http.Client
	serverURL      string
	pollInterval   time.Duration
	reportInterval time.Duration
	mu             sync.Mutex
	metrics        []models.Metrics
	pollCount      int64
}

func New(serverURL string, pollInterval, reportInterval time.Duration) *Agent {
	return &Agent{
		client:         &http.Client{Timeout: 5 * time.Second},
		serverURL:      serverURL,
		pollInterval:   pollInterval,
		reportInterval: reportInterval,
	}
}

func (a *Agent) CollectMetrics() {
	for {
		list := []models.Metrics{}
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		list = append(list,
			models.Metrics{ID: "Alloc", MType: models.Gauge, Value: floatPtr(float64(ms.Alloc))},
			models.Metrics{ID: "BuckHashSys", MType: models.Gauge, Value: floatPtr(float64(ms.BuckHashSys))},
			models.Metrics{ID: "Frees", MType: models.Gauge, Value: floatPtr(float64(ms.Frees))},
			models.Metrics{ID: "GCCPUFraction", MType: models.Gauge, Value: floatPtr(ms.GCCPUFraction)},
			models.Metrics{ID: "GCSys", MType: models.Gauge, Value: floatPtr(float64(ms.GCSys))},
			models.Metrics{ID: "HeapAlloc", MType: models.Gauge, Value: floatPtr(float64(ms.HeapAlloc))},
			models.Metrics{ID: "HeapIdle", MType: models.Gauge, Value: floatPtr(float64(ms.HeapIdle))},
			models.Metrics{ID: "HeapInuse", MType: models.Gauge, Value: floatPtr(float64(ms.HeapInuse))},
			models.Metrics{ID: "HeapObjects", MType: models.Gauge, Value: floatPtr(float64(ms.HeapObjects))},
			models.Metrics{ID: "HeapReleased", MType: models.Gauge, Value: floatPtr(float64(ms.HeapReleased))},
			models.Metrics{ID: "HeapSys", MType: models.Gauge, Value: floatPtr(float64(ms.HeapSys))},
			models.Metrics{ID: "LastGC", MType: models.Gauge, Value: floatPtr(float64(ms.LastGC))},
			models.Metrics{ID: "Lookups", MType: models.Gauge, Value: floatPtr(float64(ms.Lookups))},
			models.Metrics{ID: "MCacheInuse", MType: models.Gauge, Value: floatPtr(float64(ms.MCacheInuse))},
			models.Metrics{ID: "MCacheSys", MType: models.Gauge, Value: floatPtr(float64(ms.MCacheSys))},
			models.Metrics{ID: "MSpanInuse", MType: models.Gauge, Value: floatPtr(float64(ms.MSpanInuse))},
			models.Metrics{ID: "MSpanSys", MType: models.Gauge, Value: floatPtr(float64(ms.MSpanSys))},
			models.Metrics{ID: "Mallocs", MType: models.Gauge, Value: floatPtr(float64(ms.Mallocs))},
			models.Metrics{ID: "NextGC", MType: models.Gauge, Value: floatPtr(float64(ms.NextGC))},
			models.Metrics{ID: "NumForcedGC", MType: models.Gauge, Value: floatPtr(float64(ms.NumForcedGC))},
			models.Metrics{ID: "NumGC", MType: models.Gauge, Value: floatPtr(float64(ms.NumGC))},
			models.Metrics{ID: "OtherSys", MType: models.Gauge, Value: floatPtr(float64(ms.OtherSys))},
			models.Metrics{ID: "PauseTotalNs", MType: models.Gauge, Value: floatPtr(float64(ms.PauseTotalNs))},
			models.Metrics{ID: "StackInuse", MType: models.Gauge, Value: floatPtr(float64(ms.StackInuse))},
			models.Metrics{ID: "StackSys", MType: models.Gauge, Value: floatPtr(float64(ms.StackSys))},
			models.Metrics{ID: "Sys", MType: models.Gauge, Value: floatPtr(float64(ms.Sys))},
			models.Metrics{ID: "TotalAlloc", MType: models.Gauge, Value: floatPtr(float64(ms.TotalAlloc))},
			models.Metrics{ID: "RandomValue", MType: models.Gauge, Value: floatPtr(rand.Float64())},
		)
		a.mu.Lock()
		a.pollCount++
		a.metrics = append(list, models.Metrics{
			ID: "PollCount", MType: models.Counter, Delta: intPtr(a.pollCount),
		})
		a.mu.Unlock()
		time.Sleep(a.pollInterval)
	}

}

func (a *Agent) SendMetrics() {
	for {
		time.Sleep(a.reportInterval)
		a.mu.Lock()
		if len(a.metrics) == 0 {
			a.mu.Unlock()
			continue
		}

		batch := make([]models.Metrics, len(a.metrics))
		copy(batch, a.metrics)
		a.metrics = a.metrics[:0]
		a.pollCount = 0
		a.mu.Unlock()
		a.sendHTTP(batch)
	}
}

func (a *Agent) sendHTTP(batch []models.Metrics) {
	endpoint, err := url.JoinPath(a.serverURL, "update")
	if err != nil {
		return
	}
	for _, m := range batch {
		switch m.MType {
		case models.Gauge:
			if m.Value == nil {
				continue
			}
		case models.Counter:
			if m.Delta == nil {
				continue
			}
		default:
			continue
		}
		body, err := json.Marshal(m)
		if err != nil {
			continue
		}
		gzBody, err := gzipBytes(body)
		if err != nil {
			continue
		}
		req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(gzBody))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Content-Encoding", "gzip")
		resp, err := a.client.Do(req)
		if err != nil {
			continue
		}
		err = resp.Body.Close()
		if err != nil {
			continue
		}
	}
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func floatPtr(v float64) *float64 {
	return &v
}

func intPtr(v int64) *int64 {
	return &v
}
