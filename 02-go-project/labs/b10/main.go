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
func (l *Ledger) Balance(id string) int64 { l.mu.Lock(); defer l.mu.Unlock(); return l.balances[id] }
func Transfer(l *Ledger, from, to string, amount int64) error {
	if l == nil {
		return errors.New("nil ledger")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.version != 1 {
		return errors.New("schema not ready")
	}
	if amount <= 0 || from == to {
		return errors.New("invalid transfer")
	}
	a, aok := l.balances[from]
	b, bok := l.balances[to]
	if !aok || !bok || a < amount || b > int64(^uint64(0)>>1)-amount {
		return errors.New("invalid accounts or funds")
	}
	l.balances[from] = a - amount
	l.balances[to] = b + amount
	return nil
}
func main() {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	_ = l.Migrate(1)
	fmt.Println(Transfer(l, "a", "b", 25), l.Balance("a"), l.Balance("b"))
}
