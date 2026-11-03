//go:build exercise

package main

import (
	"fmt"
	"sync"
	"time"
)

type Pending struct {
	Verifier, Nonce string
	Expires         time.Time
}
type PendingStore struct {
	mu     sync.Mutex
	values map[string]Pending
}

func NewPendingStore() *PendingStore { return &PendingStore{values: map[string]Pending{}} }
func (s *PendingStore) Put(state string, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[state] = p
}
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	panic("exercise not implemented")
}
func main() {
	s := NewPendingStore()
	now := time.Unix(0, 0)
	s.Put("opaque", Pending{Expires: now.Add(time.Minute)})
	_, a := s.Consume("opaque", now)
	_, b := s.Consume("opaque", now)
	fmt.Println(a, b)
}

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Now
)
