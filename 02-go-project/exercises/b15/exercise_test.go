//go:build exercise

package main

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestSquares(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		got, err := Squares(context.Background(), []int{3, -2, 0, 7}, workers)
		if err != nil || !reflect.DeepEqual(got, []int{9, 4, 0, 49}) {
			t.Fatal(got, err)
		}
	}
	got, err := Squares(context.Background(), nil, 2)
	if err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := Squares(context.Background(), nil, 0); err == nil {
		t.Fatal("invalid worker count")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Squares(ctx, []int{1}, 2); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// Observe the first select, so cancellation occurs only after the pipeline is active.
type activeContext struct {
	context.Context
	active chan struct{}
	once   sync.Once
}

func (c *activeContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.active) })
	return c.Context.Done()
}
func TestActiveCancellationReturnsInputOwnership(t *testing.T) {
	for iteration := 0; iteration < 40; iteration++ {
		parent, cancel := context.WithCancel(context.Background())
		ctx := &activeContext{Context: parent, active: make(chan struct{})}
		input := make([]int, 50000)
		done := make(chan error, 1)
		go func() { _, err := Squares(ctx, input, 2); done <- err }()
		select {
		case <-ctx.active:
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("pipeline never became active")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("pipeline did not join")
		}
		// Caller owns the backing array again after return, including on cancellation.
		// Under -race this catches a producer still reading input after workers stopped.
		for i := range input {
			input[i] = iteration
		}
	}
}
