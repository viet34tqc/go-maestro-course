package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary")

func Retry(ctx context.Context, attempts int, fn func() error) error {
	if attempts < 1 || fn == nil {
		return errors.New("invalid retry policy")
	}
	var err error
	for i := 0; i < attempts; i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		err = fn()
		if !errors.Is(err, ErrTemporary) {
			return err
		}
	}
	return err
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
