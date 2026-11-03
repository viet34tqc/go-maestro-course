package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type Counter struct {
	mu       sync.RWMutex
	total    int
	observed atomic.Int64
	init     sync.Once
	label    string
}

func (c *Counter) Add(n int) {
	c.init.Do(func() { c.label = "requests" })
	c.mu.Lock()
	c.total += n
	c.mu.Unlock()
	c.observed.Add(1)
}
func (c *Counter) Snapshot() (int, int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.total, c.observed.Load()
}

func SumParallel(values []int, workers int) (int, error) {
	panic("exercise not implemented")
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Once{}
	_ = atomic.Int64{}
)
