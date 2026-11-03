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
	panic("exercise not implemented")
}

func main() {
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "ok", nil }}, 2)
	fmt.Println(r[0].Value, err)
}
