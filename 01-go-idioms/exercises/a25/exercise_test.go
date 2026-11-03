//go:build exercise

package a25

import (
	"errors"
	"strings"
	"testing"
)

type closer struct {
	calls int
	err   error
}

func (c *closer) Close() error { c.calls++; return c.err }
func TestOwned(t *testing.T) {
	opErr := errors.New("op")
	closeErr := errors.New("close")
	for _, panics := range []bool{false, true} {
		c := &closer{err: closeErr}
		err := RunOwned(c, func() error {
			if panics {
				panic(opErr)
			}
			return opErr
		})
		if c.calls != 1 || !errors.Is(err, opErr) || !errors.Is(err, closeErr) {
			t.Fatal(panics, c.calls, err)
		}
	}
	c := &closer{}
	if err := RunOwned(c, func() error { return nil }); err != nil || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	c = &closer{}
	if err := RunOwned(c, nil); err == nil || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	c = &closer{}
	if err := RunOwned(c, func() error { panic("boom") }); err == nil || !strings.Contains(err.Error(), "boom") || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	if err := RunOwned(nil, func() error { return nil }); err == nil {
		t.Fatal("nil accepted")
	}
	c = &closer{}
	if err := RunOwned(c, func() error { panic(nil) }); err == nil || c.calls != 1 {
		t.Fatal("panic nil lost", err, c.calls)
	}
}
