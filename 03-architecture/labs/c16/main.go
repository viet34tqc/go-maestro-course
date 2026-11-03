// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

type Fetch func(context.Context) (string, error)
type fetchResult struct {
	v   string
	err error
}

func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	if err := caller.Err(); err != nil {
		return "", err
	}
	if budget <= 0 {
		return "", errors.New("positive shared budget required")
	}
	// Reads only: detach cancellation and bound the independent shared work.
	work, cancel := context.WithTimeout(context.WithoutCancel(caller), budget)
	result := make(chan fetchResult, 1)
	go func() { defer cancel(); v, err := fetch(work); result <- fetchResult{v, err} }()
	select {
	case <-caller.Done():
		return "", caller.Err()
	case r := <-result:
		return r.v, r.err
	case <-work.Done():
		// Completion also cancels work for cleanup. Prefer its buffered result
		// when completion and cancellation become ready together.
		select {
		case r := <-result:
			return r.v, r.err
		default:
			return "", work.Err()
		}
	}
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
}
