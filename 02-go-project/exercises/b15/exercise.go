package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Squares(ctx context.Context, input []int, workers int) ([]int, error) {
	panic("exercise not implemented")
}

func main() {
	values, err := Squares(context.Background(), []int{3, 1, 2}, 2)
	fmt.Println(values, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Once{}
)
