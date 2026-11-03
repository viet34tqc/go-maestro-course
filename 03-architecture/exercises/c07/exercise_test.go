//go:build exercise

package main

import "testing"
import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

func TestContracts(t *testing.T) {
	boom := errors.New("provider down")
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "a", nil }, func(context.Context) (string, error) { return "", boom }}, 1)
	if err != nil || len(r) != 2 || r[0].Value != "a" || !errors.Is(r[1].Err, boom) {
		t.Fatalf("%v %v", r, err)
	}
	if _, err = FanOut(context.Background(), nil, 0); err == nil {
		t.Fatal("invalid limit accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, err = FanOut(ctx, []Job{func(context.Context) (string, error) { t.Error("cancelled job invoked"); return "", nil }}, 2)
	if err != nil || !errors.Is(r[0].Err, context.Canceled) {
		t.Fatal(r, err)
	}
	var mu sync.Mutex
	active, peak := 0, 0
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	jobs := make([]Job, 4)
	for i := range jobs {
		jobs[i] = func(context.Context) (string, error) {
			mu.Lock()
			active++
			peak = max(peak, active)
			mu.Unlock()
			entered <- struct{}{}
			<-release
			mu.Lock()
			active--
			mu.Unlock()
			return "ok", nil
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); _, _ = FanOut(context.Background(), jobs, 2) }()
	<-entered
	<-entered
	close(release)
	<-done
	if peak != 2 {
		t.Fatalf("peak concurrency=%d", peak)
	}
}
