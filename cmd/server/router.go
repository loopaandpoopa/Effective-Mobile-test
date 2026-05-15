package main

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func newRouter(log *slog.Logger, h *handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(requestLogger(log))

	r.Get("/health", h.health)
	r.Get("/openapi.yaml", h.openAPISpec)
	r.Get("/subscriptions/total", h.total)
	r.Get("/subscriptions", h.list)
	r.Post("/subscriptions", h.create)
	r.Get("/subscriptions/{id}", h.get)
	r.Put("/subscriptions/{id}", h.update)
	r.Delete("/subscriptions/{id}", h.delete)

	return r
}
