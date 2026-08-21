package main

import (
	"flag"
	"log"
	"strconv"
	"time"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/agent"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/config/env"
)

func main() {
	addr := flag.String("a", "localhost:8080", "server address")
	reportInterval := flag.Int("r", 10, "report interval in seconds")
	pollInterval := flag.Int("p", 2, "poll interval in seconds")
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

	reportIntervalEnv, err := env.Resolve(
		*reportInterval,
		"REPORT_INTERVAL",
		func(s string) (int, error) {
			return strconv.Atoi(s)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	pollIntervalEnv, err := env.Resolve(
		*pollInterval,
		"POLL_INTERVAL",
		func(s string) (int, error) {
			return strconv.Atoi(s)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	a := agent.New(
		"http://"+*addressEnv,
		time.Duration(*pollIntervalEnv)*time.Second,
		time.Duration(*reportIntervalEnv)*time.Second,
	)
	go a.CollectMetrics()
	a.SendMetrics()
}
