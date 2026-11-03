//go:build exercise

package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestCardinality(t *testing.T) {
	r := NewRecorder()
	for i := 0; i < 1000; i++ {
		r.Observe(fmt.Sprintf("/devices/%d", i), 200)
	}
	if len(r.Counts) != 1 || r.Counts["other:2xx"] != 1000 {
		t.Fatal(r.Counts)
	}
	if r.Observe("/stack.v1.DeviceService/GetDevice", 503) != "get_device:5xx" {
		t.Fatal("known route")
	}
}
func TestConcurrent(t *testing.T) {
	r := NewRecorder()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); r.Observe("x", 200) }()
	}
	wg.Wait()
	if r.Counts["other:2xx"] != 20 {
		t.Fatal(r.Counts)
	}
}
