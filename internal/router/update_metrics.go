package router

import (
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/go-chi/chi/v5"
)

func NewMetricsRouter(h handler.MetricsHandler) chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/update/{type}/{name}/{value}", h.Update)
	r.Get("/value/{type}/{name}", h.GetAccumulated)
	return r
}
