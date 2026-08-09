package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	models "github.com/crystl777/go-musthave-metrics-tpl.git/internal/model"
)

func TestSendHTTP(t *testing.T) {
	var gotMethod, gotPath, gotCT string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		_, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			t.Fatalf("IO copy returned error: %v", err)
			return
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
	if gotPath != "/update/gauge/Alloc/42.5" {
		t.Errorf("path = %q, need /update/gauge/Alloc/42.5", gotPath)
	}
	if gotCT != "text/plain" {
		t.Errorf("Content-Type = %q, need text/plain", gotCT)
	}
}
