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
	raw := Snapshot{"r", []string{"original"}, 7}
	calls := 0
	fetch := func(tenant, device string) (Snapshot, error) {
		calls++
		if tenant != "t" || device != "d" {
			t.Fatal("scope lost")
		}
		return raw, nil
	}
	s, n, err := LoadViews("t", "d", fetch)
	if err != nil || s.Name != "r" || n != 7 || calls != 1 {
		t.Fatal(s, n, err, calls)
	}
	s.Tags[0] = "changed"
	if raw.Tags[0] != "original" {
		t.Fatal("projection aliases raw snapshot")
	}
	if _, _, err = LoadViews("", "d", fetch); err == nil || calls != 1 {
		t.Fatal("invalid scope fetched")
	}
	boom := errors.New("upstream")
	if _, _, err = LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{}, boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
}
