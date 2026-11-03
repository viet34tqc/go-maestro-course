//go:build exercise

package main

import "testing"
import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

func TestContracts(t *testing.T) {
	q := &Queue{Capacity: 2}
	if !Admit(q, "a") || !Admit(q, "b") || Admit(q, "c") {
		t.Fatal("capacity policy")
	}
	if q.Accepted != 2 || q.Dropped != 1 || fmt.Sprint(q.Items) != "[a b]" {
		t.Fatal(q)
	}
	zero := &Queue{}
	if Admit(zero, "x") || zero.Dropped != 1 {
		t.Fatal("zero capacity must reject")
	}
	q2 := &Queue{Capacity: 3}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); Admit(q2, "event") }()
	}
	wg.Wait()
	if q2.Accepted != 3 || q2.Dropped != 17 {
		t.Fatal(q2)
	}
}
