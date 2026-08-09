package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/config/env"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/logger"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/router"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func main() {
	addr := flag.String("a", "localhost:8080", "server address")
	flag.Parse()

	addressSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "a" {
			addressSet = true
		}
	})

	addressEnv, err := env.Resolve[string](
		addressSet,
		*addr,
		"ADDRESS",
		func(s string) (string, error) { return s, nil },
	)
	if err != nil {
		log.Fatal(err)
	}

	storage := repository.NewMemStorage()
	metrics := service.NewMetrics(storage)
	h := handler.NewMetricsHandler(metrics)
	r := router.NewMetricsRouter(*h)

	if err := http.ListenAndServe(*addressEnv, logger.WithLogging(r)); err != nil {
		log.Println(err)
	}
}
