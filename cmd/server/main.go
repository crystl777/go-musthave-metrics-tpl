package main

import (
	"net/http"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/router"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func main() {
	storage := repository.NewMemStorage()
	metrics := service.NewMetrics(storage)
	h := handler.NewMetricsHandler(metrics)
	r := router.NewMetricsRouter(*h)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		return
	}
}
