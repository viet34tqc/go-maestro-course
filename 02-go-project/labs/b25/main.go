package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var ErrConflict = errors.New("conflict")

type Write struct {
	Tenant, Key, Payload string
	Expected             int64
}
type Result struct {
	Version int64
	Payload string
}
type recordKey struct{ tenant, key string }
type cached struct {
	fingerprint [32]byte
	result      Result
}
type Event struct {
	Tenant  string
	Version int64
	Payload string
}
type Store struct {
	mu     sync.Mutex
	state  map[string]Result
	seen   map[recordKey]cached
	outbox []Event
}

func (s *Store) Events() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.outbox...)
}

func (s *Store) Apply(w Write) (Result, error) {
	if strings.TrimSpace(w.Tenant) == "" || strings.TrimSpace(w.Key) == "" || w.Expected < 0 {
		return Result{}, errors.New("invalid write")
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", w.Expected, w.Payload)))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		s.state = make(map[string]Result)
		s.seen = make(map[recordKey]cached)
	}
	key := recordKey{w.Tenant, w.Key}
	if old, ok := s.seen[key]; ok {
		if old.fingerprint != fingerprint {
			return Result{}, ErrConflict
		}
		return old.result, nil
	}
	current := s.state[w.Tenant]
	if current.Version != w.Expected {
		return Result{}, ErrConflict
	}
	result := Result{Version: current.Version + 1, Payload: w.Payload}
	s.state[w.Tenant] = result
	s.seen[key] = cached{fingerprint, result}
	s.outbox = append(s.outbox, Event{w.Tenant, result.Version, w.Payload})
	return result, nil
}

func main() {
	var s Store
	w := Write{"acme", "key-1", "enabled", 0}
	first, err := s.Apply(w)
	retry, _ := s.Apply(w)
	fmt.Println(first.Version, retry.Version, len(s.Events()), err)
}
