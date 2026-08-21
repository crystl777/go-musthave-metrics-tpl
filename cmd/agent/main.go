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
		func(s string) (string, error) {
			return s, nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	reportIntervalSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "r" {
			reportIntervalSet = true
		}
	})

	reportIntervalEnv, err := env.Resolve[int](
		reportIntervalSet,
		*reportInterval,
		"REPORT_INTERVAL",
		func(s string) (int, error) {
			return strconv.Atoi(s)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	pollIntervalSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "p" {
			pollIntervalSet = true
		}
	})

	pollIntervalEnv, err := env.Resolve[int](
		pollIntervalSet,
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
