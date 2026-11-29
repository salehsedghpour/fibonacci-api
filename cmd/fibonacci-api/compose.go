package main

import (
	"log/slog"
	"net/http"

	"github.com/salehsedghpour/fibonacci-api/internal/config"
	"github.com/salehsedghpour/fibonacci-api/internal/domain"
	"github.com/salehsedghpour/fibonacci-api/internal/handler"
	"github.com/salehsedghpour/fibonacci-api/internal/service"
)

func compose(log *slog.Logger, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// handlers
	fib := handler.NewFibonacci(service.NewFibonacci(cfg.MaxN))

	// routes
	mux.HandleFunc(route(http.MethodGet, domain.RouteHealthz), handler.Healthz)
	mux.HandleFunc(route(http.MethodGet, domain.RouteFibonacci), fib.Get)

	return logRequests(log, mux)
}

func route(method, path string) string {
	return method + " " + path
}
