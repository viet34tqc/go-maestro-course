package a14

import (
	"errors"
	"io"
)

func Process(r io.ReadCloser, use func([]byte) error) (err error) {
	if r == nil {
		return errors.New("reader required")
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if use == nil {
		return errors.New("consumer required")
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return use(b)
}
