// Package a13 contains an intentionally unfinished student exercise.
package a13

import (
	"errors"
)

var ErrMissing = errors.New("missing")

type SourceError struct{ Source string }

func (e *SourceError) Error() string { return "source: " + e.Source }

func Load(id string, fetch func(string) (string, error)) (string, error) {
	panic("exercise not implemented")
}
