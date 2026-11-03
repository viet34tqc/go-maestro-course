package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type Code string

func MapError(ctx context.Context, err error) Code {
	if err == nil {
		return "OK"
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "DeadlineExceeded"
	case errors.Is(err, context.Canceled):
		return "Canceled"
	case errors.Is(err, ErrMissing):
		return "NotFound"
	}
	if ctx.Err() != nil {
		return MapError(context.Background(), ctx.Err())
	}
	return "Internal"
}
func main() { fmt.Println(MapError(context.Background(), fmt.Errorf("lookup: %w", ErrMissing))) }
