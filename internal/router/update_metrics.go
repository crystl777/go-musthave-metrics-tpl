package router

import (
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/handler"
	"github.com/crystl777/go-musthave-metrics-tpl.git/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func NewMetricsRouter(h handler.MetricsHandler) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.WithLogging)
	r.Use(middleware.Gzip)
	r.Get("/", h.List)
	r.Post("/update/{type}/{name}/{value}", h.Update)
	r.Post("/update/", h.UpdateJSON)
	r.Post("/update", h.UpdateJSON)
	r.Get("/value/{type}/{name}", h.GetAccumulated)
	r.Post("/value/", h.ValueJSON)
	r.Post("/value", h.ValueJSON)
	return r
}
