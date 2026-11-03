// Starter: implement the target function; supporting code is provided.
package main

import (
	"errors"
	"fmt"
	"sync"
)

// Ledger is an in-memory teaching model, not database/sql or PostgreSQL.
type Ledger struct {
	mu       sync.Mutex
	balances map[string]int64
	version  int
}

func NewLedger(b map[string]int64) *Ledger {
	copy := make(map[string]int64, len(b))
	for k, v := range b {
		copy[k] = v
	}
	return &Ledger{balances: copy}
}
func (l *Ledger) Migrate(version int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if version < l.version || version > l.version+1 {
		return errors.New("invalid migration order")
	}
	l.version = version
	return nil
}
func (l *Ledger) Balance(id string) int64                     { l.mu.Lock(); defer l.mu.Unlock(); return l.balances[id] }
func Transfer(l *Ledger, from, to string, amount int64) error { panic("exercise not implemented") }
func main() {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	_ = l.Migrate(1)
	fmt.Println(Transfer(l, "a", "b", 25), l.Balance("a"), l.Balance("b"))
}
