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
	if attempt < 1 || attempt >= maxAttempts || !f.Transient {
		return false
	}
	safe := method == "GET" || method == "HEAD" || method == "PUT" || method == "DELETE"
	// The boolean asserts that the server enforces the key, not merely sends a header.
	if !safe && !idempotencyKey {
		return false
	}
	return true
}

var ErrCircuitOpen = errors.New("circuit open")

func main() { fmt.Println(ShouldRetry("POST", false, Failure{true, true}, 1, 3)) }
