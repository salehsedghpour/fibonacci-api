// Package service holds the business logic.
package service

import (
	"fmt"
	"math/big"

	"github.com/salehsedghpour/fibonacci-api/internal/domain"
)

// Fibonacci computes Fibonacci sequences up to a limit.
type Fibonacci struct {
	maxN int
}

// NewFibonacci returns a Fibonacci that accepts n up to maxN.
func NewFibonacci(maxN int) *Fibonacci {
	return &Fibonacci{maxN: maxN}
}

// Sequence returns the first n Fibonacci numbers, starting at F(0).
func (s *Fibonacci) Sequence(n int) ([]*big.Int, error) {
	if n < 0 {
		return nil, domain.ErrNegative
	}
	if n > s.maxN {
		return nil, fmt.Errorf("%w: max is %d", domain.ErrTooLarge, s.maxN)
	}

	seq := make([]*big.Int, n)
	for i := range n {
		switch i {
		case 0:
			seq[i] = big.NewInt(0)
		case 1:
			seq[i] = big.NewInt(1)
		default:
			seq[i] = new(big.Int).Add(seq[i-1], seq[i-2])
		}
	}
	return seq, nil
}
