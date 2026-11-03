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
	g := &Group{}
	release := make(chan struct{})
	started := make(chan struct{})
	one := Start(g, "t:u:d", func() (string, error) { close(started); <-release; return "shared", nil })
	<-started
	two := Start(g, "t:u:d", func() (string, error) { t.Error("duplicate fetch"); return "wrong", nil })
	other, otherErr := Start(g, "different-scope", func() (string, error) { return "isolated", nil }).Wait()
	if other != "isolated" || otherErr != nil {
		t.Fatal(other, otherErr)
	}
	if one != two {
		t.Fatal("not coalesced")
	}
	close(release)
	for _, f := range []*Flight{one, two} {
		v, err := f.Wait()
		if err != nil || v != "shared" {
			t.Fatal(v, err)
		}
	}
	three := Start(g, "t:u:d", func() (string, error) { return "new", nil })
	v, _ := three.Wait()
	if v != "new" {
		t.Fatal("coalescing became caching")
	}
	now := time.Unix(100, 0)
	lease := &Lease{}
	if !lease.Acquire("A", time.Minute, now) || lease.Acquire("B", time.Minute, now) {
		t.Fatal("lease conflict")
	}
	if !lease.Acquire("B", time.Minute, now.Add(time.Minute)) {
		t.Fatal("expiry")
	}
	if lease.Release("A") || lease.Owner != "B" {
		t.Fatal("old owner deleted new lease")
	}
	if !lease.Release("B") {
		t.Fatal("owner release")
	}
	boom := fmt.Errorf("upstream failed")
	_, fetchErr := Start(g, "error", func() (string, error) { return "", boom }).Wait()
	if fetchErr != boom {
		t.Fatal("upstream error lost", fetchErr)
	}

}
