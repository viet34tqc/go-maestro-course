//go:build exercise

package a22

import (
	"reflect"
	"testing"
)

func TestMaps(t *testing.T) {
	var counts map[string]int
	counts = Increment(counts, "a")
	if counts["a"] != 1 {
		t.Fatal(counts)
	}
	alias := counts
	Increment(counts, "a")
	if alias["a"] != 2 {
		t.Fatal("existing map not shared")
	}
	counts["zero"] = 0
	counts["b"] = -1
	got := Snapshot(counts)
	want := []Count{{"a", 2}, {"b", -1}, {"zero", 0}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	got[0].Value = 99
	if counts["a"] != 2 {
		t.Fatal("snapshot mutation leaked")
	}
	copy := Without(counts, "a")
	if _, ok := copy["a"]; ok {
		t.Fatal(copy)
	}
	copy["b"] = 8
	if counts["b"] != -1 {
		t.Fatal("shared copy")
	}
	if _, ok := counts["zero"]; !ok {
		t.Fatal("stored zero lost")
	}
	if Without(nil, "x") == nil || Snapshot(nil) == nil {
		t.Fatal("empty contract")
	}
}

func TestWithoutAbsent(t *testing.T) {
	in := map[string]int{"a": 0}
	out := Without(in, "missing")
	out["a"] = 7
	if in["a"] != 0 || len(out) != 1 {
		t.Fatal(in, out)
	}
}
