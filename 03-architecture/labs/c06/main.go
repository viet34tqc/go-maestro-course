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

type Session struct {
	Version int
	Token   string
	Expires time.Time
}
type SessionStore struct {
	mu      sync.Mutex
	Current Session
}

func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Current.Version != expected || token == "" || !expiry.After(now) {
		return false
	}
	s.Current = Session{Version: expected + 1, Token: token, Expires: expiry}
	return true
}

func main() {
	now := time.Unix(0, 0)
	s := &SessionStore{}
	fmt.Println(SaveRotation(s, 0, "new", now.Add(time.Minute), now), s.Current.Version)
}
