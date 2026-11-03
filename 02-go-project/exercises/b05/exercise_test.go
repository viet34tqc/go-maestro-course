//go:build exercise

package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestStop(t *testing.T) {
	cleanupErr := errors.New("close failed")
	closed := 0
	drained := false
	err := Stop(context.Background(), func(context.Context) error { drained = true; return nil }, func() error { closed++; return cleanupErr })
	if !drained || closed != 1 || !errors.Is(err, cleanupErr) {
		t.Fatalf("cleanup %v %d %v", drained, closed, err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	err = Stop(ctx, func(context.Context) error { t.Fatal("drain called after deadline"); return nil }, func() error { closed++; return nil })
	if !errors.Is(err, context.DeadlineExceeded) || closed != 2 {
		t.Fatalf("deadline %v close=%d", err, closed)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	entered := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- Stop(ctx2, func(c context.Context) error { close(entered); <-c.Done(); return c.Err() }, func() error { return nil })
	}()
	<-entered
	cancel2()
	if !errors.Is(<-done, context.Canceled) {
		t.Fatal("cancellation lost")
	}
}

func TestStopJoinsCauses(t *testing.T) {
	drainErr := errors.New("drain failed")
	cleanupErr := errors.New("cleanup failed")
	err := Stop(context.Background(), func(context.Context) error { return drainErr }, func() error { return cleanupErr })
	if !errors.Is(err, drainErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("lost causes: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = Stop(ctx, func(context.Context) error { cancel(); return nil }, func() error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("callback concealed cancellation: %v", err)
	}
}
