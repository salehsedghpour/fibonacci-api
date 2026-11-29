// Package handler serves the HTTP routes of the API.
package handler

import (
	"fmt"
	"net/http"
)

// Healthz returns 200 while the process is running.
func Healthz(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "ok")
}
