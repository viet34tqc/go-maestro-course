// Educational standard-library model; see lesson for integration limits.
package main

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

type Key struct{ Tenant, Subject, Provider, Device string }
type Entry struct {
	Value   string
	Expires time.Time
	Used    uint64
}
type Cache struct {
	mu       sync.Mutex
	entries  map[Key]Entry
	capacity int
	tick     uint64
}

func NewCache(capacity int) *Cache { return &Cache{entries: map[Key]Entry{}, capacity: capacity} }
func (c *Cache) Put(key Key, value string, ttl time.Duration, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 || ttl <= 0 {
		return
	}
	for k, e := range c.entries {
		if !now.Before(e.Expires) {
			delete(c.entries, k)
		}
	}
	if _, ok := c.entries[key]; !ok && len(c.entries) >= c.capacity {
		var victim Key
		oldest := ^uint64(0)
		for k, e := range c.entries {
			if e.Used < oldest {
				victim = k
				oldest = e.Used
			}
		}
		delete(c.entries, victim)
	}
	c.tick++
	c.entries[key] = Entry{value, now.Add(ttl), c.tick}
}
func CacheGet(c *Cache, key Key, now time.Time) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if !now.Before(e.Expires) {
		delete(c.entries, key)
		return "", false
	}
	c.tick++
	e.Used = c.tick
	c.entries[key] = e
	return e.Value, true
}

func main() {
	c := NewCache(2)
	now := time.Unix(0, 0)
	k := Key{Tenant: "t", Subject: "u", Device: "d"}
	c.Put(k, "v", time.Minute, now)
	v, ok := CacheGet(c, k, now)
	fmt.Println(v, ok)
}
