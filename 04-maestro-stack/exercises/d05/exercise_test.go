//go:build exercise

package main

import (
	"testing"
)

func TestTransitions(t *testing.T) {
	if s, e := Advance(Running, Partial, Result{2, 1}); e != nil || s != Partial {
		t.Fatal(s, e)
	}
	for _, x := range []struct {
		a, b State
		r    Result
	}{{Queued, Succeeded, Result{1, 0}}, {Succeeded, Running, Result{}}, {Running, Partial, Result{1, 0}}, {Running, Succeeded, Result{1, 1}}, {Running, Failed, Result{-1, 1}}} {
		s, e := Advance(x.a, x.b, x.r)
		if e == nil || s != x.a {
			t.Fatal(s, e)
		}
	}
}
