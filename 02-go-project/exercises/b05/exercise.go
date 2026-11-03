// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"fmt"
)

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	panic("exercise not implemented")
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
}
