package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/salehsedghpour/fibonacci-api/api"
	"github.com/salehsedghpour/fibonacci-api/internal/handler"
)

func TestOpenAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.NewDocs(api.Spec).OpenAPI(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/openapi.json", nil))

	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	require.True(t, json.Valid(rec.Body.Bytes()))
}

func TestUI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.NewDocs(nil).UI(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil))

	require.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	require.Contains(t, rec.Body.String(), "/openapi.json")
	require.Contains(t, rec.Body.String(), "integrity=")
}
