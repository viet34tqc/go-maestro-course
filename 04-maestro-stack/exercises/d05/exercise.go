//go:build exercise

package main

import (
	"errors"
	"fmt"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Partial   State = "partial"
)

type Result struct{ Succeeded, Failed int }

func Advance(current State, next State, result Result) (State, error) {
	panic("exercise not implemented")
}
func main() { s, _ := Advance(Running, Partial, Result{2, 1}); fmt.Println(s) }

var (
	_ = errors.New
	_ = fmt.Sprint
)
