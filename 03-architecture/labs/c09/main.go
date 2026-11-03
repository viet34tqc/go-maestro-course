// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Queue struct {
	mu                sync.Mutex
	Items             []string
	Capacity          int
	Accepted, Dropped int
}

func Admit(q *Queue, item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Capacity <= 0 || len(q.Items) >= q.Capacity {
		q.Dropped++
		return false
	}
	q.Items = append(q.Items, item)
	q.Accepted++
	return true
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
