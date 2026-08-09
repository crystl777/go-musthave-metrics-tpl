package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/router"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func main() {
	addr := flag.String("a", "localhost:8080", "server address")
	flag.Parse()

	storage := repository.NewMemStorage()
	metrics := service.NewMetrics(storage)
	h := handler.NewMetricsHandler(metrics)
	r := router.NewMetricsRouter(*h)

	err := http.ListenAndServe(*addr, r)
	if err != nil {
		log.Println(err)
		return
	}
}
