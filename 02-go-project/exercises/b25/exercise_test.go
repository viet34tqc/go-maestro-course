//go:build exercise

package main

import (
	"errors"
	"sync"
	"testing"
)

func TestApply(t *testing.T) {
	var s Store
	w := Write{"a", "k", "on", 0}
	var wg sync.WaitGroup
	results := make(chan Result, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := s.Apply(w)
			if err != nil {
				t.Error(err)
			}
			results <- r
		}()
	}
	wg.Wait()
	close(results)
	for r := range results {
		if r.Version != 1 {
			t.Fatal(r)
		}
	}
	if len(s.Events()) != 1 {
		t.Fatal("duplicate event")
	}
	if _, err := s.Apply(Write{"a", "k", "changed", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err := s.Apply(Write{"a", "other", "lost", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	r, err := s.Apply(Write{"b", "k", "on", 0})
	if r.Version != 1 || err != nil {
		t.Fatal(r, err)
	}
	r, err = s.Apply(Write{"a", "next", "off", 1})
	if r.Version != 2 || err != nil {
		t.Fatal(r, err)
	}
	// Replay must return original result even after newer state exists.
	r, err = s.Apply(w)
	if r.Version != 1 || r.Payload != "on" || err != nil {
		t.Fatal(r, err)
	}
	copy := s.Events()
	copy[0].Payload = "mutated"
	if s.Events()[0].Payload != "on" {
		t.Fatal("outbox alias")
	}
	for _, bad := range []Write{{"", "k", "x", 0}, {"a", "", "x", 0}, {"a", "k", "x", -1}} {
		if _, err := s.Apply(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
