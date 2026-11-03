//go:build exercise

package main

import (
	"testing"
)

func TestAEAD(t *testing.T) {
	key := make([]byte, 32)
	blob, e := Seal(key, []byte("refresh-secret"), []byte("a"))
	if e != nil {
		t.Fatal(e)
	}
	p, e := Open(key, blob, []byte("a"))
	if e != nil || string(p) != "refresh-secret" {
		t.Fatal(e)
	}
	if _, e = Open(key, blob, []byte("b")); e == nil {
		t.Fatal("wrong tenant accepted")
	}
	blob[len(blob)-1] ^= 1
	if _, e = Open(key, blob, []byte("a")); e == nil {
		t.Fatal("tamper accepted")
	}
	if _, e = Open(key, []byte("short"), nil); e == nil {
		t.Fatal("short accepted")
	}
	if _, e = Open([]byte("bad"), blob, nil); e == nil {
		t.Fatal("bad key accepted")
	}
}
