//go:build exercise

package main

import (
	"bytes"
	"errors"
	"testing"
)

type brokenWriter struct{ err error }

func (w brokenWriter) Write([]byte) (int, error) { return 0, w.err }
func TestRun(t *testing.T) {
	var b bytes.Buffer
	if err := Run([]string{"check", " reporting "}, &b); err != nil || b.String() != "checked reporting\n" {
		t.Fatalf("%q %v", b.String(), err)
	}
	for _, args := range [][]string{nil, {"check"}, {"help", "x"}, {"check", " "}, {"check", "a", "extra"}} {
		b.Reset()
		if err := Run(args, &b); err == nil || b.Len() != 0 {
			t.Fatalf("invalid %v wrote %q", args, b.String())
		}
	}
	sentinel := errors.New("disk full")
	if err := Run([]string{"check", "x"}, brokenWriter{sentinel}); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if err := Run([]string{"check", "x"}, nil); err == nil {
		t.Fatal("nil output")
	}
}
