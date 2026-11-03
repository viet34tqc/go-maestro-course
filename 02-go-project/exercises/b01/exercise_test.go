//go:build exercise

package main

import "testing"

func TestLabel(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		bad      bool
	}{{" edge-1 ", "device:edge-1", false}, {"", "", true}, {"  ", "", true}} {
		got, err := Label(tc.in)
		if (err != nil) != tc.bad || got != tc.want {
			t.Fatalf("%q: got %q, %v", tc.in, got, err)
		}
	}
}
