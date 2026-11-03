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
	for _, c := range []struct {
		patch Patch
		want  int
	}{{Patch{}, 7}, {Patch{Present: true, Null: true}, 0}, {Patch{Present: true, Value: 0}, 0}, {Patch{Present: true, Value: 9}, 9}} {
		got, err := ApplyLegacy(7, c.patch)
		if err != nil || got != c.want {
			t.Fatal(c, got, err)
		}
	}
	if n, err := ApplyLegacy(7, Patch{Present: true, Value: -1}); err == nil || n != 7 {
		t.Fatal("invalid mutation", n, err)
	}
	calls := 0
	save := func(int) error { calls++; return nil }
	if err := Update(7, Patch{}, save); err != nil || calls != 0 {
		t.Fatal("no-op caused I/O")
	}
	if err := Update(7, Patch{Present: true, Value: 9}, save); err != nil || calls != 1 {
		t.Fatal("changed value not saved")
	}
	boom := errors.New("store down")
	if err := Update(7, Patch{Present: true, Value: 8}, func(int) error { return boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
}
