//go:build exercise

package main

import (
	"testing"
)

func TestPresence(t *testing.T) {
	a, e := DecodePatch([]byte(`{}`))
	if e != nil || a.Limit != nil {
		t.Fatal(a, e)
	}
	b, e := DecodePatch([]byte(`{"limit":0}`))
	if e != nil || b.Limit == nil || *b.Limit != 0 {
		t.Fatal(b, e)
	}
	if _, e = DecodePatch([]byte(`{"limit":-1}`)); e == nil {
		t.Fatal("negative accepted")
	}
	if _, e = DecodePatch([]byte(`broken`)); e == nil {
		t.Fatal("invalid JSON accepted")
	}
}
