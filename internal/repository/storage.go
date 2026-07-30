package repository

type MemStorage struct {
	gauge   map[string]float64
	counter map[string]int64
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauge:   make(map[string]float64),
		counter: make(map[string]int64),
	}
}

func (m *MemStorage) UpdateGauge(name string, value float64) {
	m.gauge[name] = value
}

func (m *MemStorage) UpdateCounter(name string, value int64) {
	m.counter[name] += value
}

func (m *MemStorage) GetGauge(name string) (float64, bool) {
	value, ok := m.gauge[name]
	if !ok {
		return 0, false
	}
	return value, true
}

func (m *MemStorage) GetCounter(name string) (int64, bool) {
	value, ok := m.counter[name]
	if !ok {
		return 0, false
	}
	return value, true
}
