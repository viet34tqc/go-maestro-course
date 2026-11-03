//go:build exercise

package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestMapping(t *testing.T) {
	for _, x := range []struct {
		e error
		w Code
	}{{nil, "OK"}, {fmt.Errorf("wrapped: %w", ErrMissing), "NotFound"}, {context.DeadlineExceeded, "DeadlineExceeded"}, {context.Canceled, "Canceled"}, {errors.New("database password=secret"), "Internal"}} {
		if got := MapError(context.Background(), x.e); got != x.w {
			t.Fatal(got, x.w)
		}
	}
}
