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
	oldCalls, newCalls := 0, 0
	boom := errors.New("modern down")
	old := func(string) (string, error) { oldCalls++; return "old", nil }
	new := func(string) (string, error) { newCalls++; return "", boom }
	if v, err := RouteMigration("other", "x", map[string]bool{"pilot": true}, old, new); err != nil || v != "old" {
		t.Fatal(v, err)
	}
	if _, err := RouteMigration("pilot", "x", map[string]bool{"pilot": true}, old, new); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if oldCalls != 1 || newCalls != 1 {
		t.Fatal("implicit fallback", oldCalls, newCalls)
	}
	if _, err := RouteMigration("", "x", nil, old, new); err == nil {
		t.Fatal("empty tenant accepted")
	}
}
