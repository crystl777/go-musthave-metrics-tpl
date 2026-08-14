package agent

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
)

func TestSendHTTP(t *testing.T) {
	var gotMethod, gotPath, gotCT, gotCE string
	var got models.Metrics
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		gotCE = r.Header.Get("Content-Encoding")
		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Errorf("gzip.NewReader: %v", err)
			return
		}
		defer zr.Close()
		if err := json.NewDecoder(zr).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	a := New(server.URL, 2*time.Second, 10*time.Second)
	v := 42.5
	a.sendHTTP([]models.Metrics{
		{ID: "Alloc", MType: models.Gauge, Value: &v},
	})
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, need POST", gotMethod)
	}
	if gotPath != "/update" {
		t.Errorf("path = %q, need /update", gotPath)
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q, need application/json", gotCT)
	}
	if gotCE != "gzip" {
		t.Errorf("Content-Encoding = %q, need gzip", gotCE)
	}
	if got.ID != "Alloc" || got.MType != models.Gauge || got.Value == nil || *got.Value != 42.5 {
		t.Errorf("body = %+v, need gauge Alloc=42.5", got)
	}
}
