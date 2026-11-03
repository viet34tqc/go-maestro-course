// Package a24 demonstrates io.Reader, io.Writer và bounded streaming.
package a24

import (
	"errors"
	"fmt"
	"io"
)

var ErrTooLarge = errors.New("input exceeds limit")

func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
	if dst == nil || src == nil || max < 0 {
		return 0, fmt.Errorf("invalid copy argument")
	}
	n, err := io.Copy(dst, io.LimitReader(src, max))
	if err != nil {
		return n, err
	}
	extra, err := io.CopyN(io.Discard, src, 1)
	if extra > 0 {
		return n, ErrTooLarge
	}
	if err != nil && err != io.EOF {
		return n, err
	}
	return n, nil
}
