//go:build exercise

package main

import (
	"testing"
)

func TestBind(t *testing.T) {
	if def, err := Bind("/v1/devices/x", ""); err != nil || def.Limit != 10 {
		t.Fatal(def, err)
	}
	r, e := Bind("/v1/devices/cpe-1", "limit=20")
	if e != nil || r.Limit != 20 || r.Device != "cpe-1" {
		t.Fatal(r, e)
	}
	for _, x := range [][2]string{{"/v1/devices/a%2Fb", ""}, {"/v1/devices/a", "limit=0"}, {"/v1/devices/a", "limit=1&limit=2"}, {"/v1/devices/a", "tenant=spoof"}, {"/bad", ""}} {
		if _, e := Bind(x[0], x[1]); e == nil {
			t.Fatal(x)
		}
	}
}
