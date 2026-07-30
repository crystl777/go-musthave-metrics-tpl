package service

import (
	"errors"
	"fmt"
)

type MetricsStorage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
	GetGauge(name string) (float64, bool)
	GetCounter(name string) (int64, bool)
}

type Metrics struct {
	storage MetricsStorage
}

var ErrNotFound = errors.New("metric not found")
var ErrInvalidType = errors.New("invalid metric type")

func NewMetrics(storage MetricsStorage) *Metrics {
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
