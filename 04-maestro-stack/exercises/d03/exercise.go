//go:build exercise

package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type Code string

func MapError(ctx context.Context, err error) Code { panic("exercise not implemented") }
func main()                                        { fmt.Println(MapError(context.Background(), fmt.Errorf("lookup: %w", ErrMissing))) }

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
)
