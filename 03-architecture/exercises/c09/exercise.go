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
	panic("exercise not implemented")
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
