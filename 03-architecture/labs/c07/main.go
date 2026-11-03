// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Job func(context.Context) (string, error)
type Result struct {
	Value string
	Err   error
}

func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error) {
	if limit < 1 {
		return nil, errors.New("positive limit required")
	}
	out := make([]Result, len(jobs))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range min(limit, len(jobs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				if err := ctx.Err(); err != nil {
					out[i].Err = err
					continue
				}
				out[i].Value, out[i].Err = jobs[i](ctx)
			}
		}()
	}
	for i := range jobs {
		indices <- i
	}
	close(indices)
	wg.Wait()
	return out, nil
}

func main() {
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "ok", nil }}, 2)
	fmt.Println(r[0].Value, err)
}
