//go:build exercise

package main

import (
	"sync"
	"testing"
	"time"
)

func TestConsume(t *testing.T) {
	s := NewPendingStore()
	if _, ok := s.Consume("missing", time.Unix(0, 0)); ok {
		t.Fatal("missing accepted")
	}
	now := time.Unix(0, 0)
	s.Put("a", Pending{Verifier: "v", Nonce: "n", Expires: now.Add(time.Minute)})
	p, ok := s.Consume("a", now)
	if !ok || p.Verifier != "v" {
		t.Fatal(p, ok)
	}
	if _, ok := s.Consume("a", now); ok {
		t.Fatal("replay")
	}
	s.Put("b", Pending{Expires: now})
	if _, ok := s.Consume("b", now); ok {
		t.Fatal("expiry boundary")
	}
}
func TestSingleWinner(t *testing.T) {
	s := NewPendingStore()
	s.Put("a", Pending{Expires: time.Unix(100, 0)})
	var wg sync.WaitGroup
	wins := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, ok := s.Consume("a", time.Unix(0, 0)); wins <- ok }()
	}
	wg.Wait()
	close(wins)
	n := 0
	for ok := range wins {
		if ok {
			n++
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
}
