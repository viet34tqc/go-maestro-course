// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary")

func Retry(ctx context.Context, attempts int, fn func() error) error {
	panic("exercise not implemented")
}
func main() {
	calls := 0
	err := Retry(context.Background(), 3, func() error {
		calls++
		if calls < 2 {
			return ErrTemporary
		}
		return nil
	})
	fmt.Println(calls, err)
}
