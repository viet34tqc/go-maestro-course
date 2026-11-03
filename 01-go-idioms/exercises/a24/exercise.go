// Package a24 contains the student exercise.
package a24

import (
	"errors"
	"io"
)

var ErrTooLarge = errors.New("input exceeds limit")

func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
	panic("exercise not implemented")
}
