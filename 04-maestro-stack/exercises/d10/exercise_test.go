//go:build exercise

package main

import (
	"testing"
)

func TestSnapshot(t *testing.T) {
	p := &Plane{}
	n := Snapshot{"v1", map[string]string{"rpc": "host"}, map[string]string{"/": "rpc"}}
	if e := p.Publish(n); e != nil {
		t.Fatal(e)
	}
	n.Routes["/"] = "broken"
	if p.Active.Routes["/"] != "rpc" {
		t.Fatal("alias")
	}
	if e := p.Publish(Snapshot{"v2", nil, map[string]string{"/": "missing"}}); e == nil || p.Active.Version != "v1" || p.LastRejected != "v2" {
		t.Fatal(p, e)
	}
	if p.Publish(Snapshot{Version: "v1"}) == nil {
		t.Fatal("duplicate")
	}
}
