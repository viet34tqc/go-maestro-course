//go:build exercise

package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestRetry(t *testing.T) {
	permanent := errors.New("permission denied")
	for _, tc := range []struct {
		name                string
		sequence            []error
		attempts, wantCalls int
		want                error
	}{{"success", []error{nil}, 3, 1, nil}, {"recovered", []error{fmt.Errorf("upstream: %w", ErrTemporary), nil}, 3, 2, nil}, {"bounded", []error{ErrTemporary, ErrTemporary}, 2, 2, ErrTemporary}, {"permanent", []error{permanent}, 3, 1, permanent}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := Retry(context.Background(), tc.attempts, func() error {
				if calls >= len(tc.sequence) {
					t.Fatal("extra call")
				}
				e := tc.sequence[calls]
				calls++
				return e
			})
			if calls != tc.wantCalls || !errors.Is(err, tc.want) {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Retry(ctx, 3, func() error { t.Fatal("called after cancel"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Retry(context.Background(), 0, func() error { return nil }); err == nil {
		t.Fatal("zero attempts accepted")
	}
}
