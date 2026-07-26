package service

import "github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"

type Metrics struct {
	storage repository.MetricsStorage
}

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
