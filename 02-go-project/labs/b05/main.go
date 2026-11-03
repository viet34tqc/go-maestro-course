package main

import (
	"context"
	"errors"
	"fmt"
)

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	defer func() { err = errors.Join(err, cleanup()) }()
	if err = ctx.Err(); err != nil {
		return err
	}
	err = drain(ctx)
	if ctx.Err() != nil {
		err = errors.Join(err, ctx.Err())
	}
	return err
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
}
