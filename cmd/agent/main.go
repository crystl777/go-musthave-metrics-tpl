package main

import "github.com/crystl777/go-musthave-metrics-tpl.git/internal/agent"

func main() {
	a := agent.New("http://localhost:8080")
	go a.CollectMetrics()
	a.SendMetrics()
}
