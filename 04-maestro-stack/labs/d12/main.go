package main

import (
	"context"
	"fmt"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	active   int
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return false
	}
	g.active++
	return true
}
func (g *Gate) Leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == 0 {
		panic("unbalanced Leave")
	}
	g.active--
	if g.draining && g.active == 0 {
		close(g.done)
	}
}
func (g *Gate) Drain(ctx context.Context) error {
	g.mu.Lock()
	if !g.draining {
		g.draining = true
		if g.active == 0 {
			close(g.done)
		}
	}
	done := g.done
	g.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func main() { g := NewGate(); _ = g.Drain(context.Background()); fmt.Println(g.Enter()) }
