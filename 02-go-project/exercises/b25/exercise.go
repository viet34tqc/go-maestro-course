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
	panic("exercise not implemented")
}

func main() {
	var s Store
	w := Write{"acme", "key-1", "enabled", 0}
	first, err := s.Apply(w)
	retry, _ := s.Apply(w)
	fmt.Println(first.Version, retry.Version, len(s.Events()), err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = sha256.Sum256
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
	_ = sync.Once{}
)
