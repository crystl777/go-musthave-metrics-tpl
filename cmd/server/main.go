package main

import (
	"flag"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/config/env"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/repository"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/router"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/service"
)

func main() {
	addr := flag.String("a", "localhost:8080", "server address")
	storeInterval := flag.Int("i", 300, "store interval in seconds")
	filePath := flag.String("f", "/tmp/metrics-db.json", "file storage path")
	restore := flag.Bool("r", true, "restore metrics from file")
	flag.Parse()

	addressEnv, err := env.Resolve(
		*addr,
		"ADDRESS",
		func(s string) (string, error) {
			return s, nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	storeIntervalEnv, err := env.Resolve(
		*storeInterval,
		"STORE_INTERVAL",
		func(s string) (int, error) {
			return strconv.Atoi(s)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	filePathEnv, err := env.Resolve(
		*filePath,
		"FILE_STORAGE_PATH",
		func(s string) (string, error) {
			return s, nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	restoreEnv, err := env.Resolve(
		*restore,
		"RESTORE",
		func(s string) (bool, error) {
			return strconv.ParseBool(s)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	mem := repository.NewMemStorage()
	storage := repository.NewFileStorage(mem, *filePathEnv, *storeIntervalEnv == 0)
	if *restoreEnv {
		if err := storage.Read(); err != nil {
			log.Fatal(err)
		}
	}

	metrics := service.NewMetrics(storage)
	h := handler.NewMetricsHandler(metrics)
	r := router.NewMetricsRouter(*h)

	if *storeIntervalEnv > 0 {
		go func() {
			ticker := time.NewTicker(time.Duration(*storeIntervalEnv) * time.Second)
			for range ticker.C {
				if err := storage.Save(); err != nil {
					slog.Error("failed to save metrics", "err", err)
				}
			}
		}()
	}

	if err := http.ListenAndServe(*addressEnv, r); err != nil {
		log.Println(err)
	}
}
