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
	valid := current == Queued && next == Running || current == Running && (next == Succeeded || next == Failed || next == Partial)
	if !valid {
		return current, errors.New("invalid transition")
	}
	if result.Succeeded < 0 || result.Failed < 0 {
		return current, errors.New("negative count")
	}
	if next == Succeeded && (result.Succeeded == 0 || result.Failed != 0) || next == Failed && (result.Failed == 0 || result.Succeeded != 0) || next == Partial && (result.Succeeded == 0 || result.Failed == 0) {
		return current, errors.New("inconsistent result")
	}
	return next, nil
}
func main() { s, _ := Advance(Running, Partial, Result{2, 1}); fmt.Println(s) }
