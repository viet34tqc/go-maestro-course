package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Squares(ctx context.Context, input []int, workers int) ([]int, error) {
	if workers < 1 {
		return nil, errors.New("workers must be positive")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	type job struct{ index, value int }
	type result struct{ index, value int }
	jobs := make(chan job)
	results := make(chan result, workers)
	producerDone := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					select {
					case results <- result{j.index, j.value * j.value}:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	go func() {
		defer close(producerDone)
		defer close(jobs)
		for i, v := range input {
			select {
			case jobs <- job{i, v}:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); <-producerDone; close(results) }()
	out := make([]int, len(input))
	for r := range results {
		out[r.index] = r.value
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	values, err := Squares(context.Background(), []int{3, 1, 2}, 2)
	fmt.Println(values, err)
}
