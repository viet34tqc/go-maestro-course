package a05

import (
	"fmt"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	d, err := Normalize(Options{})
	if err != nil || d.Timeout != time.Second || d.Limit != 20 {
		t.Fatal(d, err)
	}
	o := Options{Timeout: 2 * time.Second, Limit: 5}
	got, err := Normalize(o)
	if err != nil || got != o {
		t.Fatal(got, err)
	}
	for _, o := range []Options{{Timeout: -1}, {Limit: -1}} {
		if _, err := Normalize(o); err == nil {
			t.Fatal("negative accepted")
		}
	}
}

func Example() {
	o, _ := Normalize(Options{Limit: 5})
	fmt.Println(o.Timeout, o.Limit)
	// Output:
	// 1s 5
}
