package repository

import (
	"sync"
)

type MemStorage struct {
	mu      sync.RWMutex
	gauge   map[string]float64
	counter map[string]int64
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauge:   make(map[string]float64),
		counter: make(map[string]int64),
	}
}

func (m *MemStorage) UpdateGauge(name string, value float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gauge[name] = value
	return nil
}

func (m *MemStorage) UpdateCounter(name string, value int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counter[name] += value
	return nil
}

func (m *MemStorage) SetCounter(name string, value int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counter[name] = value
}

func (m *MemStorage) GetGauge(name string) (float64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.gauge[name]
	if !ok {
		return 0, false
	}
	return value, true
}

func (m *MemStorage) GetCounter(name string) (int64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.counter[name]
	if !ok {
		return 0, false
	}
	return value, true
}

func (m *MemStorage) GetGauges() map[string]float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]float64, len(m.gauge))
	for name, value := range m.gauge {
		result[name] = value
	}
	return result
}

func (m *MemStorage) GetCounters() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string]int64, len(m.counter))
	for name, value := range m.counter {
		result[name] = value
	}
	return result
}
