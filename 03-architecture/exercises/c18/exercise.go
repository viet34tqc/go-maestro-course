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

type UpstreamError struct {
	Provider, Code            string
	Status                    int
	Retryable, OutcomeUnknown bool
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s: %s (%d)", e.Provider, e.Code, e.Status)
}
func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

func main() {
	err := fmt.Errorf("adapter: %w", &UpstreamError{"ao", "busy", 503, true, false})
	fmt.Println(RetryUpstream(err, true, 1, 3))
}
