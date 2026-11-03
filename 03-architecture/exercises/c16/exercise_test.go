//go:build exercise

package main

import "testing"
import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

func TestContracts(t *testing.T) {
	initial, initialErr := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ready", nil })
	if initial != "ready" || initialErr != nil {
		t.Fatal(initial, initialErr)
	}

	caller, cancel := context.WithCancel(context.Background())
	entered := make(chan context.Context, 1)
	release := make(chan struct{})
	finished := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := SharedFetch(caller, time.Minute, func(work context.Context) (string, error) {
			entered <- work
			<-release
			defer close(finished)
			return "ok", work.Err()
		})
		done <- err
	}()
	work := <-entered
	if _, ok := work.Deadline(); !ok {
		t.Fatal("shared fetch unbounded")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if work.Err() != nil {
		t.Fatal("caller cancelled shared read")
	}
	close(release)
	<-finished
	if _, err := SharedFetch(context.Background(), 0, func(context.Context) (string, error) { t.Error("invalid budget fetched"); return "", nil }); err == nil {
		t.Fatal("zero budget accepted")
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := SharedFetch(ctx, time.Second, func(context.Context) (string, error) { t.Error("cancelled caller fetched"); return "", nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	v, err := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ok", nil })
	if v != "ok" || err != nil {
		t.Fatal(v, err)
	}
}
