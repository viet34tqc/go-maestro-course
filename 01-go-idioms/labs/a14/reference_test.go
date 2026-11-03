package a14

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

var errUse = errors.New("use")
var errClose = errors.New("close")
var errInput = errors.New("input")

type resource struct {
	reader   io.Reader
	closes   int
	closeErr error
}

func (r *resource) Read(p []byte) (int, error) { return r.reader.Read(p) }
func (r *resource) Close() error               { r.closes++; return r.closeErr }

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errInput }
func TestCleanup(t *testing.T) {
	r := &resource{reader: strings.NewReader("ok")}
	err := Process(r, func(b []byte) error {
		if string(b) != "ok" {
			t.Fatal(string(b))
		}
		return nil
	})
	if err != nil || r.closes != 1 {
		t.Fatal(err, r.closes)
	}
	r = &resource{reader: strings.NewReader("x"), closeErr: errClose}
	err = Process(r, func([]byte) error { return errUse })
	if !errors.Is(err, errUse) || !errors.Is(err, errClose) || r.closes != 1 {
		t.Fatal(err, r.closes)
	}
	r = &resource{reader: brokenReader{}}
	called := false
	err = Process(r, func([]byte) error { called = true; return nil })
	if !errors.Is(err, errInput) || called || r.closes != 1 {
		t.Fatal(err, called)
	}
	r = &resource{reader: strings.NewReader("")}
	if err := Process(r, nil); err == nil || r.closes != 1 {
		t.Fatal(err)
	}
}

func Example() {
	err := Process(io.NopCloser(strings.NewReader("ok")), func(b []byte) error { fmt.Println(string(b)); return nil })
	fmt.Println(err)
	// Output:
	// ok
	// <nil>
}
