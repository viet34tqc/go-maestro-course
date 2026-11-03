//go:build exercise

package main

import (
	"reflect"
	"testing"
)

func TestBuildPlan(t *testing.T) {
	for _, work := range []string{"", "off"} {
		p, err := BuildPlan(work, "")
		if err != nil || p.Work != "off" || !reflect.DeepEqual(p.Commands, []string{"go mod verify", "go vet ./...", "go test ./..."}) {
			t.Fatal(p, err)
		}
	}
	for _, tc := range [][2]string{{"/tmp/go.work", ""}, {"auto", ""}, {"off", "../pkg"}, {"off", "a\nb"}} {
		if _, err := BuildPlan(tc[0], tc[1]); err == nil {
			t.Fatal(tc)
		}
	}
}
