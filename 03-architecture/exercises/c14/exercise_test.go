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
	now := time.Unix(1, 0)
	c := NewCache(2)
	a := Key{Tenant: "t", Subject: "u", Device: "a"}
	b := Key{Tenant: "t", Subject: "u", Device: "b"}
	d := Key{Tenant: "t", Subject: "u", Device: "d"}
	c.Put(a, "A", time.Minute, now)
	c.Put(b, "B", time.Minute, now)
	if v, ok := CacheGet(c, a, now); !ok || v != "A" {
		t.Fatal(v, ok)
	}
	c.Put(d, "D", time.Minute, now)
	if _, ok := CacheGet(c, b, now); ok {
		t.Fatal("LRU not evicted")
	}
	if _, ok := CacheGet(c, a, now.Add(time.Minute)); ok {
		t.Fatal("TTL boundary accepted")
	}
	other := d
	other.Subject = "other"
	if _, ok := CacheGet(c, other, now); ok {
		t.Fatal("identity isolation")
	}
	z := NewCache(0)
	z.Put(a, "x", time.Minute, now)
	if _, ok := CacheGet(z, a, now); ok {
		t.Fatal("disabled cache")
	}
}
