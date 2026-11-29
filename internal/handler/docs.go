package handler

import (
	_ "embed"
	"net/http"
)

//go:embed docs.html
var docsHTML []byte

// Docs serves the OpenAPI spec and the Swagger UI page.
type Docs struct {
	spec []byte
}

// NewDocs returns a Docs handler that serves spec.
func NewDocs(spec []byte) *Docs {
	return &Docs{spec: spec}
}

// OpenAPI returns the spec as JSON.
func (d *Docs) OpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(d.spec)
}

// UI returns the Swagger UI page.
func (d *Docs) UI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(docsHTML)
}
