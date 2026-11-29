package domain

import "errors"

// Errors returned by the service for a bad n.
var (
	ErrNegative = errors.New("n must not be negative")
	ErrTooLarge = errors.New("n is too large")
)
