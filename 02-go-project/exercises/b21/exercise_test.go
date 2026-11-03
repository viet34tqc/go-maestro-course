//go:build exercise

package main

import (
	"reflect"
	"testing"
)

func TestMigrationPlan(t *testing.T) {
	p, err := MigrationPlan("expand", true, false)
	if err != nil || !reflect.DeepEqual(p, []string{"ADD nullable column", "deploy dual-write"}) {
		t.Fatal(p, err)
	}
	p, err = MigrationPlan("backfill", true, false)
	if err != nil || len(p) != 2 {
		t.Fatal(p, err)
	}
	p, err = MigrationPlan("contract", false, true)
	if err != nil || !reflect.DeepEqual(p, []string{"set NOT NULL", "drop old column"}) {
		t.Fatal(p, err)
	}
	for _, tc := range []struct {
		phase       string
		old, filled bool
	}{{"contract", true, true}, {"contract", false, false}, {"contract", true, false}, {"typo", false, true}} {
		if _, err := MigrationPlan(tc.phase, tc.old, tc.filled); err == nil {
			t.Fatal(tc)
		}
	}
}
