package service

import (
	"errors"
	"fmt"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
)

type MetricsStorage interface {
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, value int64) error
	GetGauge(name string) (float64, bool)
	GetCounter(name string) (int64, bool)
	GetGauges() map[string]float64
	GetCounters() map[string]int64
}

type Metrics struct {
	storage MetricsStorage
}

type MetricItem struct {
	Name  string
	Value string
}

var ErrNotFound = errors.New("metric not found")
var ErrInvalidType = errors.New("invalid metric type")
var ErrInvalidID = errors.New("invalid metric id")
var ErrInvalidValue = errors.New("invalid metric value")

func NewMetrics(storage MetricsStorage) *Metrics {
	return &Metrics{
		storage: storage,
	}
}

func (s *Metrics) UpdateGauge(name string, value float64) error {
	return s.storage.UpdateGauge(name, value)
}

func (s *Metrics) UpdateCounter(name string, value int64) error {
	return s.storage.UpdateCounter(name, value)
}

func (s *Metrics) UpdateMetric(m models.Metrics) (models.Metrics, error) {
	if m.ID == "" {
		return models.Metrics{}, ErrInvalidID
	}
	switch m.MType {
	case models.Gauge:
		if m.Value == nil {
			return models.Metrics{}, ErrInvalidValue
		}
		if err := s.UpdateGauge(m.ID, *m.Value); err != nil {
			return models.Metrics{}, err
		}
		value, _ := s.storage.GetGauge(m.ID)
		return models.Metrics{ID: m.ID, MType: models.Gauge, Value: &value}, nil
	case models.Counter:
		if m.Delta == nil {
			return models.Metrics{}, ErrInvalidValue
		}
		if err := s.UpdateCounter(m.ID, *m.Delta); err != nil {
			return models.Metrics{}, err
		}
		delta, _ := s.storage.GetCounter(m.ID)
		return models.Metrics{ID: m.ID, MType: models.Counter, Delta: &delta}, nil
	default:
		return models.Metrics{}, fmt.Errorf("%w: %s", ErrInvalidType, m.MType)
	}
}

func (s *Metrics) GetMetric(m models.Metrics) (models.Metrics, error) {
	if m.ID == "" {
		return models.Metrics{}, ErrInvalidID
	}
	switch m.MType {
	case models.Gauge:
		value, ok := s.storage.GetGauge(m.ID)
		if !ok {
			return models.Metrics{}, fmt.Errorf("%w: %q", ErrNotFound, m.ID)
		}
		return models.Metrics{ID: m.ID, MType: models.Gauge, Value: &value}, nil
	case models.Counter:
		delta, ok := s.storage.GetCounter(m.ID)
		if !ok {
			return models.Metrics{}, fmt.Errorf("%w: %q", ErrNotFound, m.ID)
		}
		return models.Metrics{ID: m.ID, MType: models.Counter, Delta: &delta}, nil
	default:
		return models.Metrics{}, fmt.Errorf("%w: %s", ErrInvalidType, m.MType)
	}
}

func (s *Metrics) GetAccumulated(typeName, name string) (float64, int64, error) {
	switch typeName {
	case "gauge":
		value, ok := s.storage.GetGauge(name)
		if !ok {
			return 0, 0, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		return value, 0, nil
	case "counter":
		value, ok := s.storage.GetCounter(name)
		if !ok {
			return 0, 0, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		return 0, value, nil
	default:
		return 0, 0, fmt.Errorf("%w: %s", ErrInvalidType, typeName)
	}
}

func (s *Metrics) ListAll() []MetricItem {
	gauges := s.storage.GetGauges()
	counters := s.storage.GetCounters()
	items := make([]MetricItem, 0, len(gauges)+len(counters))
	for name, value := range gauges {
		items = append(items, MetricItem{Name: name, Value: fmt.Sprintf("%v", value)})
	}
	for name, value := range counters {
		items = append(items, MetricItem{Name: name, Value: fmt.Sprintf("%d", value)})
	}
	return items
}
