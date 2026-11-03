//go:build exercise

package main

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{" Device-A ", "device-a"}, {"", ""}, {"\tABC\n", "abc"}, {"  ĐIỆN ", "điện"}, {"a b", "a b"}} {
		if got := Normalize(tc.in); got != tc.want {
			t.Fatalf("%q got %q", tc.in, got)
		}
	}
}

var result string

func BenchmarkNormalize(b *testing.B) {
	s := " Device-" + strings.Repeat("A", 128) + " "
	b.ReportAllocs()
	for b.Loop() {
		result = Normalize(s)
	}
}
func FuzzNormalize(f *testing.F) {
	for _, s := range []string{" Device-A ", "", "ĐIỆN", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Normalize(s)
		if Normalize(got) != got {
			t.Fatalf("not idempotent %q", got)
		}
		if strings.TrimSpace(got) != got {
			t.Fatalf("not trimmed %q", got)
		}
	})
}
