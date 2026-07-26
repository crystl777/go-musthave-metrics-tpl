package main

import (
	"flag"
	"time"

	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/agent"
)

func main() {
	addr := flag.String("a", "localhost:8080", "server address")
	reportInterval := flag.Int("r", 10, "report interval in seconds")
	pollInterval := flag.Int("p", 2, "poll interval in seconds")
	flag.Parse()

	a := agent.New(
		"http://"+*addr,
		time.Duration(*pollInterval)*time.Second,
		time.Duration(*reportInterval)*time.Second,
	)
	go a.CollectMetrics()
	a.SendMetrics()
}
