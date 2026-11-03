//go:build exercise

package main

import (
	"context"
	"testing"
)

func TestDrain(t *testing.T) {
	g := NewGate()
	if !g.Enter() {
		t.Fatal("admission")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Drain(ctx) == nil {
		t.Fatal("active wait must cancel")
	}
	if g.Enter() {
		t.Fatal("accepted during drain")
	}
	g.Leave()
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestEmptyDrain(t *testing.T) {
	g := NewGate()
	if e := g.Drain(context.Background()); e != nil || g.Enter() {
		t.Fatal(e)
	}
}
