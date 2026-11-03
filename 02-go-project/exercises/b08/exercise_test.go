//go:build exercise

package main

import (
	"errors"
	"testing"
)

func TestCheck(t *testing.T) {
	if err := Check([]Result{{Name: "vet"}, {Name: "race"}}); err != nil {
		t.Fatal(err)
	}
	err := Check([]Result{{Name: "z", Err: errors.New("bad")}, {Name: "a", Err: errors.New("bad")}})
	if err == nil || err.Error() != "failed gates: a, z" {
		t.Fatalf("%v", err)
	}
	for _, rows := range [][]Result{nil, {{Name: " "}}, {{Name: "test"}, {Name: "test"}}} {
		if err := Check(rows); err == nil {
			t.Fatalf("accepted %v", rows)
		}
	}
}
