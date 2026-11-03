package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Limit is per Map invocation, not global across requests. fn must honor ctx.
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	if limit < 1 || fn == nil {
		return nil, errors.New("invalid limit or callback")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]int, len(in))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	for n := 0; n < limit && n < len(in); n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				v, err := fn(ctx, in[i])
				if err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					continue
				}
				out[i] = v
			}
		}()
	}
send:
	for i := range in {
		select {
		case <-ctx.Done():
			break send
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if first != nil {
		return nil, first
	}
	return out, nil
}
func main() {
	v, err := Map(context.Background(), 2, []int{3, 1}, func(_ context.Context, n int) (int, error) { return n * n, nil })
	fmt.Println(v, err)
}
