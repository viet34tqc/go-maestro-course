//go:build exercise

package main

import (
	"sync"
	"testing"
)

func TestSumParallel(t *testing.T) {
	for _, workers := range []int{1, 2, 7} {
		got, err := SumParallel([]int{2, -5, 8, 0}, workers)
		if got != 5 || err != nil {
			t.Fatal(got, err)
		}
	}
	if _, err := SumParallel(nil, 0); err == nil {
		t.Fatal("workers")
	}
	var c Counter
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Add(2); c.Snapshot() }()
	}
	wg.Wait()
	total, count := c.Snapshot()
	if total != 40 || count != 20 || c.label != "requests" {
		t.Fatal(total, count, c.label)
	}
}
