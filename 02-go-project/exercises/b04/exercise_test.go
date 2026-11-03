//go:build exercise

package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{{nil, 200}, {ErrMissing, 404}, {fmt.Errorf("lookup: %w", ErrMissing), 404}, {errors.Join(errors.New("audit"), ErrConflict), 409}, {errors.New("missing"), 500}} {
		if got := Status(tc.err); got != tc.want {
			t.Fatalf("%v got %d want %d", tc.err, got, tc.want)
		}
	}
}
