//go:build exercise

package a07

import (
	"testing"
)

func TestZeroSet(t *testing.T) {
	var s Set
	if s.Has("x") || s.Len() != 0 {
		t.Fatal("zero must be empty")
	}
	s.Add("x")
	s.Add("x")
	s.Add("")
	if !s.Has("x") || !s.Has("") || s.Len() != 2 {
		t.Fatal("set semantics")
	}
}
