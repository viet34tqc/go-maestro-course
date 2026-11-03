package a11

import (
	"errors"
	"io"
)

type CountingReader struct {
	inner io.Reader
	bytes int
}

func (r *CountingReader) Bytes() int { return r.bytes }

func NewCountingReader(inner io.Reader) (*CountingReader, error) {
	if inner == nil {
		return nil, errors.New("reader required")
	}
	return &CountingReader{inner: inner}, nil
}
func (r *CountingReader) Read(p []byte) (int, error) {
	n, err := r.inner.Read(p)
	r.bytes += n
	return n, err
}
