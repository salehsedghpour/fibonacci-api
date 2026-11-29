package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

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
