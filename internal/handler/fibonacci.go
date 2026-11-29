package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/salehsedghpour/fibonacci-api/internal/domain"
	"github.com/salehsedghpour/fibonacci-api/internal/service"
)

// Fibonacci serves the Fibonacci endpoint.
type Fibonacci struct {
	svc *service.Fibonacci
}

// NewFibonacci returns a Fibonacci handler that uses svc.
func NewFibonacci(svc *service.Fibonacci) *Fibonacci {
	return &Fibonacci{svc: svc}
}

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// Get returns the first n Fibonacci numbers.
func (h *Fibonacci) Get(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	n, err := parseN(q)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	format := q.Get("format")
	if format != "" && format != "number" && format != "string" {
		writeProblem(w, http.StatusBadRequest, "format must be number or string")
		return
	}

	seq, err := h.svc.Sequence(n)
	if errors.Is(err, domain.ErrNegative) || errors.Is(err, domain.ErrTooLarge) {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if format == "string" {
		strs := make([]string, len(seq))
		for i, v := range seq {
			strs[i] = v.String()
		}
		writeJSON(w, "application/json", http.StatusOK, strs)
		return
	}
	writeJSON(w, "application/json", http.StatusOK, seq)
}

func parseN(q url.Values) (int, error) {
	vals := q["n"]
	if len(vals) == 0 {
		return 0, errors.New("n is required")
	}
	if len(vals) > 1 {
		return 0, errors.New("n must be given once")
	}
	n, err := strconv.Atoi(vals[0])
	if err != nil {
		return 0, errors.New("n must be an integer")
	}
	if strconv.Itoa(n) != vals[0] {
		return 0, errors.New("n must be a plain decimal number")
	}
	return n, nil
}

func writeProblem(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, "application/problem+json", status, problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
}

func writeJSON(w http.ResponseWriter, contentType string, status int, v any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	// the status is already sent, so a write error cannot be reported
	_ = json.NewEncoder(w).Encode(v)
}
