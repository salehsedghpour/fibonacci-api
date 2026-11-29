package config_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/salehsedghpour/fibonacci-api/internal/config"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		addr     string
		level    string
		request  string
		shutdown string
		maxN     string
		want     config.Config
		wantErr  string
	}{
		{
			name: "defaults",
			want: config.Config{Addr: ":8080", LogLevel: slog.LevelInfo, RequestTimeout: 10 * time.Second, ShutdownTimeout: 5 * time.Second, MaxN: 1000},
		},
		{
			name: "all set",
			addr: "127.0.0.1:9000", level: "debug", request: "3s", shutdown: "1s", maxN: "50",
			want: config.Config{Addr: "127.0.0.1:9000", LogLevel: slog.LevelDebug, RequestTimeout: 3 * time.Second, ShutdownTimeout: time.Second, MaxN: 50},
		},
		{
			name: "bad request timeout", request: "abc",
			wantErr: "FIBONACCI_REQUEST_TIMEOUT: time: invalid duration",
		},
		{
			name: "zero request timeout", request: "0s",
			wantErr: "FIBONACCI_REQUEST_TIMEOUT must be positive",
		},
		{
			name: "zero shutdown timeout", shutdown: "0s",
			wantErr: "FIBONACCI_SHUTDOWN_TIMEOUT must be positive",
		},
		{
			name: "bad max n", maxN: "abc",
			wantErr: "FIBONACCI_MAX_N: strconv.Atoi",
		},
		{
			name: "zero max n", maxN: "0",
			wantErr: "FIBONACCI_MAX_N must be positive",
		},
		{
			name: "bad log level", level: "loud",
			wantErr: "FIBONACCI_LOG_LEVEL",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("FIBONACCI_ADDR", tt.addr)
			t.Setenv("FIBONACCI_LOG_LEVEL", tt.level)
			t.Setenv("FIBONACCI_REQUEST_TIMEOUT", tt.request)
			t.Setenv("FIBONACCI_SHUTDOWN_TIMEOUT", tt.shutdown)
			t.Setenv("FIBONACCI_MAX_N", tt.maxN)

			got, err := config.New()
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, *got)
		})
	}
}
