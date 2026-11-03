//go:build exercise

package main

import "testing"
import (
	"errors"
	"fmt"
	"strconv"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strconv.Atoi
)

func TestContracts(t *testing.T) {
	d, err := MapDevice(UpstreamDevice{"d", "0"})
	if err != nil || d.RateMbps != 0 || d.ID != "d" {
		t.Fatalf("%v %v", d, err)
	}
	for _, r := range []UpstreamDevice{{"", "10"}, {"d", "-1"}, {"d", "oops"}} {
		if _, err := MapDevice(r); err == nil {
			t.Fatalf("accepted %#v", r)
		}
	}
}
