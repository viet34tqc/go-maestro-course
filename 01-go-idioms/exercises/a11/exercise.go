// Package a11 contains an intentionally unfinished student exercise.
package a11

import (
	"io"
)

type CountingReader struct {
	inner io.Reader
	bytes int
}

func (r *CountingReader) Bytes() int { return r.bytes }

func NewCountingReader(inner io.Reader) (*CountingReader, error) {
	panic("exercise not implemented")
}
func (r *CountingReader) Read(p []byte) (int, error) {
	panic("exercise not implemented")
}
