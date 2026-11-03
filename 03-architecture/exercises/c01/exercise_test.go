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
	p := &Plane{}
	routes := map[string]string{"/v1": "a"}
	if err := ApplySnapshot(p, Snapshot{1, routes}); err != nil {
		t.Fatal(err)
	}
	routes["/v1"] = "mutated"
	if p.Active.Routes["/v1"] != "a" {
		t.Fatal("snapshot aliases caller map")
	}
	for _, s := range []Snapshot{{1, map[string]string{"/v1": "b"}}, {2, map[string]string{"": "bad"}}} {
		if ApplySnapshot(p, s) == nil {
			t.Fatal("accepted invalid snapshot")
		}
		if p.Active.Version != 1 || p.Active.Routes["/v1"] != "a" {
			t.Fatal("invalid config changed active state")
		}
	}
}
