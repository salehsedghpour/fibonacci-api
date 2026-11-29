package service_test

import (
	"math/big"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/salehsedghpour/fibonacci-api/internal/domain"
	"github.com/salehsedghpour/fibonacci-api/internal/service"
)

func toStrings(seq []*big.Int) []string {
	out := make([]string, len(seq))
	for i, v := range seq {
		out[i] = v.String()
	}
	return out
}

func TestSequence(t *testing.T) {
	svc := service.NewFibonacci(1000)

	tests := []struct {
		n    int
		want []string // the whole list, for small n
		last string   // the last value, for big n
	}{
		{n: 0, want: []string{}},
		{n: 1, want: []string{"0"}},
		{n: 2, want: []string{"0", "1"}},
		{n: 5, want: []string{"0", "1", "1", "2", "3"}},
		{n: 93, last: "7540113804746346429"},
		{n: 94, last: "12200160415121876738"},
		{n: 95, last: "19740274219868223167"},
		{n: 1000, last: "26863810024485359386146727202142923967616609318986952340123175997617981700247881689338369654483356564191827856161443356312976673642210350324634850410377680367334151172899169723197082763985615764450078474174626"},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.n), func(t *testing.T) {
			seq, err := svc.Sequence(tt.n)
			require.NoError(t, err)

			got := toStrings(seq)
			require.Len(t, got, tt.n)
			if tt.last == "" {
				require.Equal(t, tt.want, got)
				return
			}
			require.Equal(t, tt.last, got[tt.n-1])
		})
	}
}

func TestSequenceErrors(t *testing.T) {
	svc := service.NewFibonacci(1000)

	_, err := svc.Sequence(-1)
	require.ErrorIs(t, err, domain.ErrNegative)

	_, err = svc.Sequence(1001)
	require.ErrorIs(t, err, domain.ErrTooLarge)
}

func TestSequenceNoSharedValues(t *testing.T) {
	seq, err := service.NewFibonacci(1000).Sequence(10)
	require.NoError(t, err)

	seq[3].SetInt64(99)
	require.Equal(t, "3", seq[4].String())
}
