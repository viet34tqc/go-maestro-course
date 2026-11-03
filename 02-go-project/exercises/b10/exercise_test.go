//go:build exercise

package main

import (
	"math"
	"sync"
	"testing"
)

func TestTransfer(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	if err := Transfer(l, "a", "b", 1); err == nil {
		t.Fatal("schema gate ignored")
	}
	if err := l.Migrate(1); err != nil {
		t.Fatal(err)
	}
	if err := l.Migrate(1); err != nil {
		t.Fatal("migration not idempotent")
	}
	if err := l.Migrate(3); err == nil {
		t.Fatal("migration skipped")
	}
	for _, tc := range []struct {
		from, to string
		n        int64
	}{{"a", "b", 101}, {"a", "b", 0}, {"a", "a", 1}, {"missing", "b", 1}} {
		if err := Transfer(l, tc.from, tc.to, tc.n); err == nil {
			t.Fatal("invalid transfer accepted")
		}
		if l.Balance("a") != 100 || l.Balance("b") != 0 {
			t.Fatal("partial write")
		}
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Transfer(l, "a", "b", 5); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if l.Balance("a") != 50 || l.Balance("b") != 50 {
		t.Fatal("lost update")
	}
	overflow := NewLedger(map[string]int64{"a": 2, "b": math.MaxInt64})
	_ = overflow.Migrate(1)
	if err := Transfer(overflow, "a", "b", 1); err == nil || overflow.Balance("a") != 2 {
		t.Fatal("overflow rollback")
	}
}
