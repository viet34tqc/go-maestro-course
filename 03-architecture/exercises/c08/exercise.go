// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Failure struct{ Transient, OutcomeUnknown bool }

func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

var ErrCircuitOpen = errors.New("circuit open")

func main() { fmt.Println(ShouldRetry("POST", false, Failure{true, true}, 1, 3)) }
