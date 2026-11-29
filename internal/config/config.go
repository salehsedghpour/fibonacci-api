// Package config reads the server settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config holds the server settings.
type Config struct {
	Addr            string
	LogLevel        slog.Level
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxN            int
}

// New reads the settings from FIBONACCI_* env vars.
func New() (*Config, error) {
	var cfg Config
	var err error

	cfg.Addr = readString("FIBONACCI_ADDR", ":8080")
	if cfg.LogLevel, err = readLogLevel("FIBONACCI_LOG_LEVEL", slog.LevelInfo); err != nil {
		return nil, err
	}
	if cfg.RequestTimeout, err = readDuration("FIBONACCI_REQUEST_TIMEOUT", 10*time.Second); err != nil {
		return nil, err
	}
	if cfg.ShutdownTimeout, err = readDuration("FIBONACCI_SHUTDOWN_TIMEOUT", 5*time.Second); err != nil {
		return nil, err
	}
	if cfg.MaxN, err = readInt("FIBONACCI_MAX_N", 1000); err != nil {
		return nil, err
	}

	if cfg.RequestTimeout <= 0 {
		return nil, errors.New("FIBONACCI_REQUEST_TIMEOUT must be positive")
	}
	if cfg.ShutdownTimeout <= 0 {
		return nil, errors.New("FIBONACCI_SHUTDOWN_TIMEOUT must be positive")
	}
	if cfg.MaxN <= 0 {
		return nil, errors.New("FIBONACCI_MAX_N must be positive")
	}
	return &cfg, nil
}

func readString(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func readDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}

func readInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}

func readLogLevel(key string, def slog.Level) (slog.Level, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(v)); err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return level, nil
}
