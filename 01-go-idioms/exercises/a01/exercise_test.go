//go:build exercise

package a01

import (
	"testing"
)

func TestSnapshot(t *testing.T) {
	tags := []string{"edge"}
	d := Snapshot("router", tags)
	tags[0] = "changed"
	if d.Name != "router" || d.Tags[0] != "edge" {
		t.Fatal("snapshot must own a copy", d)
	}
	d.Tags[0] = "private"
	if tags[0] != "changed" {
		t.Fatal("alias to caller")
	}
	if x := Snapshot("", nil); x.Name != "" || len(x.Tags) != 0 {
		t.Fatal(x)
	}
}
