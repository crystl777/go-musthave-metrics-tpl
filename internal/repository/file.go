package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
)

type FileStorage struct {
	*MemStorage
	path     string
	syncSave bool
}

func NewFileStorage(mem *MemStorage, path string, syncSave, restore bool) (*FileStorage, error) {
	f := &FileStorage{
		MemStorage: mem,
		path:       path,
		syncSave:   syncSave,
	}
	if restore {
		if err := f.load(); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (f *FileStorage) UpdateGauge(name string, value float64) error {
	if err := f.MemStorage.UpdateGauge(name, value); err != nil {
		return err
	}
	if f.syncSave {
		return f.Save()
	}
	return nil
}

func (f *FileStorage) UpdateCounter(name string, value int64) error {
	if err := f.MemStorage.UpdateCounter(name, value); err != nil {
		return err
	}
	if f.syncSave {
		return f.Save()
	}
	return nil
}

func (f *FileStorage) Save() error {
	f.mu.RLock()
	items := make([]models.Metrics, 0, len(f.gauge)+len(f.counter))
	for name, value := range f.gauge {
		v := value
		items = append(items, models.Metrics{ID: name, MType: models.Gauge, Value: &v})
	}
	for name, delta := range f.counter {
		d := delta
		items = append(items, models.Metrics{ID: name, MType: models.Counter, Delta: &d})
	}
	f.mu.RUnlock()

	data, err := json.Marshal(items)
	if err != nil {
		return err
	}

	dir := filepath.Dir(f.path)
	tmp, err := os.CreateTemp(dir, filepath.Base(f.path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, f.path)
}

func (f *FileStorage) load() error {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	var items []models.Metrics
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	for _, item := range items {
		switch item.MType {
		case models.Gauge:
			if item.Value != nil {
				if err := f.MemStorage.UpdateGauge(item.ID, *item.Value); err != nil {
					return err
				}
			}
		case models.Counter:
			if item.Delta != nil {
				f.MemStorage.SetCounter(item.ID, *item.Delta)
			}
		}
	}
	return nil
}
