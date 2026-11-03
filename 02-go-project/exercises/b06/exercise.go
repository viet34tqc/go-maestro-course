// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"fmt"
)

// Limit is per Map invocation, not global across requests. fn must honor ctx.
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	panic("exercise not implemented")
}
func main() {
	v, err := Map(context.Background(), 2, []int{3, 1}, func(_ context.Context, n int) (int, error) { return n * n, nil })
	fmt.Println(v, err)
}
