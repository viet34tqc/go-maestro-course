//go:build exercise

package main

import (
	"sync"
	"testing"
)

func TestSlowClient(t *testing.T) {
	h := NewHub()
	defer h.Close()
	slow := h.Join("slow", 1)
	fast := h.Join("fast", 2)
	if h.Publish("a") != 0 || h.Publish("b") != 1 {
		t.Fatal("drop policy")
	}
	if <-slow != "a" {
		t.Fatal("buffer")
	}
	if _, ok := <-slow; ok {
		t.Fatal("slow not closed")
	}
	if <-fast != "a" || <-fast != "b" {
		t.Fatal("fast blocked")
	}
}
func TestConcurrent(t *testing.T) {
	h := NewHub()
	h.Join("x", 100)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); h.Publish("x") }()
	}
	wg.Wait()
	h.Close()
}
