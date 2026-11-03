package a12

import (
	"fmt"
	"testing"
)

func TestLookup(t *testing.T) {
	c := Config{"disabled": 0, "workers": 4}
	if v, ok := Lookup(c, "disabled"); !ok || v != 0 {
		t.Fatal(v, ok)
	}
	if v, ok := Lookup(c, "workers"); !ok || v != 4 {
		t.Fatal(v, ok)
	}
	for _, c := range []Config{nil, {}, c} {
		if v, ok := Lookup(c, "missing"); ok || v != 0 {
			t.Fatal(v, ok)
		}
	}
}

func Example() {
	v, ok := Lookup(Config{"disabled": 0}, "disabled")
	fmt.Println(v, ok)
	// Output:
	// 0 true
}
