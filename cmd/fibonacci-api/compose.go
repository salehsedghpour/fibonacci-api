package main

import (
	"log/slog"
	"net/http"

	"github.com/salehsedghpour/fibonacci-api/internal/domain"
	"github.com/salehsedghpour/fibonacci-api/internal/handler"
)

func compose(log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(route(http.MethodGet, domain.RouteHealthz), handler.Healthz)
	return logRequests(log, mux)
}

func route(method, path string) string {
	return method + " " + path
}
