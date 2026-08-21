package repository

import (
	"path/filepath"
	"testing"
)

func TestFileStorageSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.json")
	fs, err := NewFileStorage(NewMemStorage(), path, false, false)
	if err != nil {
		t.Fatalf("NewFileStorage: %v", err)
	}
	if err := fs.UpdateGauge("LastGC", 125.5); err != nil {
		t.Fatalf("UpdateGauge: %v", err)
	}
	if err := fs.UpdateCounter("NumGC", 42); err != nil {
		t.Fatalf("UpdateCounter: %v", err)
	}

	if err := fs.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	restored, err := NewFileStorage(NewMemStorage(), path, false, true)
	if err != nil {
		t.Fatalf("NewFileStorage restore: %v", err)
	}
	gauge, ok := restored.GetGauge("LastGC")
	if !ok || gauge != 125.5 {
		t.Errorf("LastGC = %v, %v, want 125.5", gauge, ok)
	}
	counter, ok := restored.GetCounter("NumGC")
	if !ok || counter != 42 {
		t.Errorf("NumGC = %v, %v, want 42", counter, ok)
	}
}
