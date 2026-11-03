//go:build exercise

package main

import "testing"
import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	ps := map[string]any{"bad": 1, "ao": Provider("A"), "cc": Provider("C")}
	if _, err := ResolveFirst([]string{"missing", "ao"}, ps); !errors.Is(err, ErrMissing) {
		t.Fatal("unexpected fallback", err)
	}
	if _, err := ResolveFirst([]string{"bad", "ao"}, ps); !errors.Is(err, ErrCapability) {
		t.Fatal("capability fallback", err)
	}
	r, err := ResolveFirst([]string{"cc", "ao"}, ps)
	if err != nil || r.Read() != "C" {
		t.Fatal(r, err)
	}
	if _, err := ResolveFirst(nil, ps); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
	all, err := ResolveAll([]string{"bad", "missing", "ao", "cc"}, ps)
	if err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
}
