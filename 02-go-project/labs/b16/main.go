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
	if workers < 1 {
		return 0, errors.New("workers must be positive")
	}
	var c Counter
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			for i := offset; i < len(values); i += workers {
				c.Add(values[i])
			}
		}(worker)
	}
	wg.Wait()
	total, _ := c.Snapshot()
	return total, nil
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }
