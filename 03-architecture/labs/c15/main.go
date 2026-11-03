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

type Flight struct {
	done  chan struct{}
	value string
	err   error
}

func (f *Flight) Wait() (string, error) { <-f.done; return f.value, f.err }

type Group struct {
	mu     sync.Mutex
	active map[string]*Flight
}

// Start coalesces only in this process; fetch owns its execution timeout.
func Start(g *Group, key string, fetch func() (string, error)) *Flight {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == nil {
		g.active = map[string]*Flight{}
	}
	if f, ok := g.active[key]; ok {
		return f
	}
	f := &Flight{done: make(chan struct{})}
	g.active[key] = f
	go func() { f.value, f.err = fetch(); g.mu.Lock(); delete(g.active, key); close(f.done); g.mu.Unlock() }()
	return f
}

type Lease struct {
	Owner string
	Until time.Time
}

func (l *Lease) Acquire(owner string, ttl time.Duration, now time.Time) bool {
	if owner == "" || ttl <= 0 || now.Before(l.Until) {
		return false
	}
	l.Owner = owner
	l.Until = now.Add(ttl)
	return true
}
func (l *Lease) Release(owner string) bool {
	if owner == "" || owner != l.Owner {
		return false
	}
	l.Owner = ""
	l.Until = time.Time{}
	return true
}

func main() {
	g := &Group{}
	v, err := Start(g, "tenant:user:device", func() (string, error) { return "snapshot", nil }).Wait()
	fmt.Println(v, err)
}
