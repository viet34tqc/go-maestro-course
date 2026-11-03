//go:build exercise

package main

import "testing"

func TestDigest(t *testing.T) {
	if got := Digest(nil); got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("empty SHA-256: %s", got)
	}

	a := map[string]string{"a": "bc", "d": "e"}
	b := map[string]string{"d": "e", "a": "bc"}
	if Digest(a) != Digest(b) {
		t.Fatal("insertion order changed digest")
	}
	before := Digest(a)
	if a["a"] != "bc" || len(a) != 2 {
		t.Fatal("input mutated")
	}
	a["a"] = "changed"
	if Digest(a) == before {
		t.Fatal("content change invisible")
	}
	if Digest(map[string]string{"ab": "c"}) == Digest(map[string]string{"a": "bc"}) {
		t.Fatal("ambiguous serialization")
	}
	if len(Digest(nil)) != 64 {
		t.Fatal("empty manifest hash missing")
	}
}
