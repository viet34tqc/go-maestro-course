// Package a25 demonstrates Panic, recover, errors và resource boundaries.
package a25

import (
	"errors"
	"fmt"
	"io"
)

func RunOwned(resource io.Closer, operation func() error) (err error) {
	if resource == nil {
		return fmt.Errorf("nil resource")
	}
	defer func() {
		var panicErr error
		if p := recover(); p != nil {
			if cause, ok := p.(error); ok {
				panicErr = fmt.Errorf("operation panic: %w", cause)
			} else {
				panicErr = fmt.Errorf("operation panic: %v", p)
			}
		}
		err = errors.Join(err, panicErr, resource.Close())
	}()
	if operation == nil {
		return fmt.Errorf("nil operation")
	}
	return operation()
}
