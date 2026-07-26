package service

import (
	"errors"
	"fmt"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
)

type Metrics struct {
	storage repository.MetricsStorage
}

var ErrNotFound = errors.New("metric not found")
var ErrInvalidType = errors.New("invalid metric type")

func NewMetrics(storage repository.MetricsStorage) *Metrics {
	return &Metrics{
		storage: storage,
	}
}

func (s *Metrics) UpdateGauge(name string, value float64) error {
	s.storage.UpdateGauge(name, value)
	return nil
}

func (s *Metrics) UpdateCounter(name string, value int64) error {
	s.storage.UpdateCounter(name, value)
	return nil
}

func (s *Metrics) GetAccumulated(typeName, name string) (float64, int64, error) {
	switch typeName {
	case "gauge":
		value, ok := s.storage.GetGauge(name)
		if !ok {
			return 0, 0, ErrNotFound
		}
		return value, 0, nil
	case "counter":
		value, ok := s.storage.GetCounter(name)
		if !ok {
			return 0, 0, ErrNotFound
		}
		return 0, value, nil
	default:
		return 0, 0, fmt.Errorf("%w: %s", ErrInvalidType, typeName)
	}
}
