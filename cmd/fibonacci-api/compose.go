package main

import (
	"log/slog"
	"net/http"

	"github.com/salehsedghpour/fibonacci-api/api"
	"github.com/salehsedghpour/fibonacci-api/internal/config"
	"github.com/salehsedghpour/fibonacci-api/internal/domain"
	"github.com/salehsedghpour/fibonacci-api/internal/handler"
	"github.com/salehsedghpour/fibonacci-api/internal/service"
)

func compose(log *slog.Logger, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// handlers
	fib := handler.NewFibonacci(service.NewFibonacci(cfg.MaxN))
	docs := handler.NewDocs(api.Spec)

	// routes
	mux.HandleFunc(route(http.MethodGet, domain.RouteHealthz), handler.Healthz)
	mux.HandleFunc(route(http.MethodGet, domain.RouteFibonacci), fib.Get)
	mux.HandleFunc(route(http.MethodGet, domain.RouteOpenAPI), docs.OpenAPI)
	mux.HandleFunc(route(http.MethodGet, domain.RouteDocs), docs.UI)

	return logRequests(log, mux)
}

func route(method, path string) string {
	return method + " " + path
}
