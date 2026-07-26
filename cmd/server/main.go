package main

import (
	"net/http"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func main() {
	storage := repository.NewMemStorage()
	svc := service.NewMetrics(storage)
	h := handler.NewMetricsHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /update/{type}/{name}/{value}", h.Update)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		return
	}
}
