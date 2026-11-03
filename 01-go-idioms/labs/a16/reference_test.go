package a16

import (
	"fmt"
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	if got := Unique([]int{3, 1, 3, 2, 1}); !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Fatal(got)
	}
	type ID string
	if got := Unique([]ID{"a", "a", "b"}); !reflect.DeepEqual(got, []ID{"a", "b"}) {
		t.Fatal(got)
	}
	if got := Unique[int](nil); got == nil || len(got) != 0 {
		t.Fatal("canonical empty output", got)
	}
	in := []string{"a", "b"}
	out := Unique(in)
	out[0] = "x"
	if in[0] != "a" {
		t.Fatal("output aliases input")
	}
}

func Example() {
	fmt.Println(Unique([]int{3, 1, 3, 2, 1}))
	// Output:
	// [3 1 2]
}
