package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/salehsedghpour/fibonacci-api/api"
	"github.com/salehsedghpour/fibonacci-api/internal/config"
)

func TestCompose(t *testing.T) {
	var logs bytes.Buffer
	srv := httptest.NewServer(compose(slog.New(slog.NewJSONHandler(&logs, nil)), &config.Config{MaxN: 1000}))
	defer srv.Close()

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodGet, "/api/v1/fibonacci?n=5", http.StatusOK},
		{http.MethodGet, "/openapi.json", http.StatusOK},
		{http.MethodGet, "/docs", http.StatusOK},
		{http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
		{http.MethodGet, "/nope", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tt.method, srv.URL+tt.path, nil)
			require.NoError(t, err)
			resp, err := srv.Client().Do(req)
			require.NoError(t, err)
			resp.Body.Close()

			require.Equal(t, tt.want, resp.StatusCode)
		})
	}

	require.Contains(t, logs.String(), `"status":405`)
}

func TestSpecPathsAreServed(t *testing.T) {
	var spec struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(api.Spec, &spec))

	srv := httptest.NewServer(compose(slog.New(slog.DiscardHandler), &config.Config{MaxN: 1000}))
	defer srv.Close()

	for path, methods := range spec.Paths {
		for method := range methods {
			req, err := http.NewRequestWithContext(t.Context(), strings.ToUpper(method), srv.URL+path, nil)
			require.NoError(t, err)
			resp, err := srv.Client().Do(req)
			require.NoError(t, err)
			resp.Body.Close()

			require.NotEqual(t, http.StatusNotFound, resp.StatusCode, "%s %s", method, path)
			require.NotEqual(t, http.StatusMethodNotAllowed, resp.StatusCode, "%s %s", method, path)
		}
	}
}
