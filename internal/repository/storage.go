package repository

type MetricsStorage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
	GetGauge(name string) (float64, bool)
	GetCounter(name string) (int64, bool)
}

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

func (m *MemStorage) UpdateGauge(name string, value float64) {
	m.Gauge[name] = value
}

func (m *MemStorage) UpdateCounter(name string, value int64) {
	m.Counter[name] += value
}

func (m *MemStorage) GetGauge(name string) (float64, bool) {
	value, ok := m.Gauge[name]
	if !ok {
		return 0, false
	}
	return value, true
}

func (m *MemStorage) GetCounter(name string) (int64, bool) {
	value, ok := m.Counter[name]
	if !ok {
		return 0, false
	}
	return value, true
}
