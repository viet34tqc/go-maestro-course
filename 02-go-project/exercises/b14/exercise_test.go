//go:build exercise

package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestResolveTenant(t *testing.T) {
	ctx := WithTenant(context.Background(), "acme")
	got, err := ResolveTenant(ctx, func(child context.Context, tenant string) (string, error) {
		if tenant != "acme" || child.Value(tenantKey{}) != "acme" {
			t.Fatal("lost value")
		}
		if _, ok := child.Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		return "ok", nil
	})
	if got != "ok" || err != nil {
		t.Fatalf("%q %v", got, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	calls := 0
	_, err = ResolveTenant(canceled, func(context.Context, string) (string, error) { calls++; return "", nil })
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal(err, calls)
	}
	_, err = ResolveTenant(context.Background(), nil)
	if !errors.Is(err, ErrTenant) {
		t.Fatal(err)
	}
	boom := errors.New("upstream")
	_, err = ResolveTenant(ctx, func(context.Context, string) (string, error) { return "", boom })
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	parent, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()
	_, err = ResolveTenant(parent, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	_, err = ResolveTenant(ctx, nil)
	if err == nil {
		t.Fatal("nil dependency")
	}
}
