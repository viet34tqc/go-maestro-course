package a21

import (
	"fmt"
	"reflect"
	"testing"
)

func TestWindow(t *testing.T) {
	src := []int{1, 2, 3, 4}
	tail := []int{8, 9}
	got, err := WindowCopy(src, 1, 3, tail...)
	if err != nil || !reflect.DeepEqual(got, []int{2, 3, 8, 9}) {
		t.Fatal(got, err)
	}
	got[0] = 99
	got[2] = 77
	if src[1] != 2 || tail[0] != 8 {
		t.Fatal("alias")
	}
	for _, p := range [][2]int{{-1, 1}, {2, 1}, {0, 5}} {
		if _, err := WindowCopy(src, p[0], p[1]); err == nil {
			t.Fatal(p)
		}
	}
	empty, err := WindowCopy(nil, 0, 0)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	x, err := WindowCopy(src, 4, 4, 5)
	if err != nil || !reflect.DeepEqual(x, []int{5}) {
		t.Fatal(x, err)
	}
}

func Example() {
	src := []int{1, 2, 3}
	out, _ := WindowCopy(src, 1, 3, 9)
	out[0] = 7
	fmt.Println(src, out)
	// Output:
	// [1 2 3] [7 3 9]
}
