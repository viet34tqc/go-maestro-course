//go:build exercise

package main

import "testing"
import (
	"fmt"
	"sync"
	"time"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Second
)

func TestContracts(t *testing.T) {
	now := time.Unix(100, 0)
	s := &SessionStore{}
	if !SaveRotation(s, 0, "new", now.Add(time.Minute), now) {
		t.Fatal("rotation rejected")
	}
	if SaveRotation(s, 0, "stale", now.Add(time.Minute), now) {
		t.Fatal("stale writer won")
	}
	if SaveRotation(s, 1, "expired", now, now) {
		t.Fatal("expired accepted")
	}
	if SaveRotation(s, 1, "", now.Add(time.Minute), now) {
		t.Fatal("empty token accepted")
	}
	if s.Current.Token != "new" || s.Current.Version != 1 {
		t.Fatal(s.Current)
	}
	concurrent := &SessionStore{}
	wins := make(chan bool, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() { defer wg.Done(); wins <- SaveRotation(concurrent, 0, "winner", now.Add(time.Minute), now) }()
	}
	wg.Wait()
	close(wins)
	count := 0
	for won := range wins {
		if won {
			count++
		}
	}
	if count != 1 || concurrent.Current.Version != 1 {
		t.Fatal("CAS has multiple winners", count)
	}

}
