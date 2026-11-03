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
	panic("exercise not implemented")
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
}
