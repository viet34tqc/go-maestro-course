//go:build exercise

package main

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestMap(t *testing.T) {
	if _, err := Map(context.Background(), 0, nil, func(context.Context, int) (int, error) { return 0, nil }); err == nil {
		t.Fatal("invalid limit accepted")
	}
	if _, err := Map(context.Background(), 1, nil, nil); err == nil {
		t.Fatal("nil callback accepted")
	}
	if out, err := Map(context.Background(), 1, nil, func(context.Context, int) (int, error) { t.Fatal("empty input invoked callback"); return 0, nil }); err != nil || len(out) != 0 {
		t.Fatalf("empty input: %v %v", out, err)
	}

	var active, peak atomic.Int32
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	var got []int
	var err error
	go func() {
		got, err = Map(context.Background(), 2, []int{3, 1, 2}, func(_ context.Context, n int) (int, error) {
			a := active.Add(1)
			for p := peak.Load(); a > p && !peak.CompareAndSwap(p, a); p = peak.Load() {
			}
			started <- struct{}{}
			<-release
			active.Add(-1)
			return n * n, nil
		})
		close(done)
	}()
	<-started
	<-started
	close(release)
	<-done
	if err != nil || !reflect.DeepEqual(got, []int{9, 1, 4}) || peak.Load() != 2 {
		t.Fatalf("%v %v peak=%d", got, err, peak.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Map(ctx, 1, []int{1}, func(context.Context, int) (int, error) { t.Fatal("called after cancel"); return 0, nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	sentinel := errors.New("provider")
	if _, err := Map(context.Background(), 1, []int{1}, func(context.Context, int) (int, error) { return 0, sentinel }); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}
