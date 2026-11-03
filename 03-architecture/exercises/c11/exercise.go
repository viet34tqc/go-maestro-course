// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

// Forward models a stream pump, not WebSocket framing or reconnect delivery.
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	panic("exercise not implemented")
}

func main() {
	in := make(chan string, 1)
	out := make(chan string, 1)
	in <- "event"
	close(in)
	err := Forward(context.Background(), in, out)
	fmt.Println(<-out, err)
}
