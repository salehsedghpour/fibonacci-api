package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/salehsedghpour/fibonacci-api/internal/handler"
	"github.com/salehsedghpour/fibonacci-api/internal/service"
)

const last1000 = "26863810024485359386146727202142923967616609318986952340123175997617981700247881689338369654483356564191827856161443356312976673642210350324634850410377680367334151172899169723197082763985615764450078474174626"

func get(t testing.TB, query string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/fibonacci?"+query, nil)
	handler.NewFibonacci(service.NewFibonacci(1000)).Get(rec, req)
	return rec
}

func badRequest(detail string) string {
	return `{"type":"about:blank","title":"Bad Request","status":400,"detail":"` + detail + `"}` + "\n"
}

func TestGet(t *testing.T) {
	tests := []struct {
		query string
		code  int
		body  string // the exact body, for small n and errors
		size  int    // the list length, for big n
		last  string // the last value, for big n
	}{
		{query: "n=0", code: 200, body: "[]\n"},
		{query: "n=1", code: 200, body: "[0]\n"},
		{query: "n=2", code: 200, body: "[0,1]\n"},
		{query: "n=5", code: 200, body: "[0,1,1,2,3]\n"},
		{query: "n=93", code: 200, size: 93, last: "7540113804746346429"},
		{query: "n=94", code: 200, size: 94, last: "12200160415121876738"},
		{query: "n=100", code: 200, size: 100, last: "218922995834555169026"},
		{query: "n=1000", code: 200, size: 1000, last: last1000},
		{query: "n=1001", code: 400, body: badRequest("n is too large: max is 1000")},
		{query: "n=-1", code: 400, body: badRequest("n must not be negative")},
		{query: "n=+5", code: 400, body: badRequest("n must be an integer")},
		{query: "n=007", code: 400, body: badRequest("n must be a plain decimal number")},
		{query: "n=-0", code: 400, body: badRequest("n must be a plain decimal number")},
		{query: "n=abc", code: 400, body: badRequest("n must be an integer")},
		{query: "n=5&n=5", code: 400, body: badRequest("n must be given once")},
		{query: "", code: 400, body: badRequest("n is required")},
		{query: "n=5&format=string", code: 200, body: `["0","1","1","2","3"]` + "\n"},
		{query: "n=5&format=bad", code: 400, body: badRequest("format must be number or string")},
	}
	for _, tt := range tests {
		name := tt.query
		if name == "" {
			name = "no query"
		}
		t.Run(name, func(t *testing.T) {
			rec := get(t, tt.query)

			require.Equal(t, tt.code, rec.Code)
			wantType := "application/json"
			if tt.code != http.StatusOK {
				wantType = "application/problem+json"
			}
			require.Equal(t, wantType, rec.Header().Get("Content-Type"))

			if tt.last == "" {
				require.Equal(t, tt.body, rec.Body.String())
				return
			}
			var got []json.RawMessage
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
			require.Len(t, got, tt.size)
			require.Equal(t, tt.last, string(got[tt.size-1]))
		})
	}
}

func FuzzFibonacciN(f *testing.F) {
	for _, n := range []string{"0", "5", "1000", "1001", "-1", "+5", "007", "abc", ""} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n string) {
		rec := get(t, url.Values{"n": {n}}.Encode())

		require.Contains(t, []int{http.StatusOK, http.StatusBadRequest}, rec.Code)
	})
}

func BenchmarkFibonacci(b *testing.B) {
	for b.Loop() {
		get(b, "n=1000")
	}
}
