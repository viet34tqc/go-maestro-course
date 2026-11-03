//go:build exercise

package main

import (
	"testing"
)

func TestPolicy(t *testing.T) {
	if e := Authorize(Identity{"a", []string{"operator"}}, Resource{"a"}, "reboot"); e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		i Identity
		r Resource
		p string
	}{{Identity{"a", []string{"operator"}}, Resource{"b"}, "read"}, {Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot"}, {Identity{"a", []string{"admin-typo"}}, Resource{"a"}, "read"}, {Identity{}, Resource{}, "read"}} {
		if Authorize(x.i, x.r, x.p) == nil {
			t.Fatal(x)
		}
	}
}
