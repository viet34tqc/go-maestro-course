package a03

import (
	"fmt"
	"testing"
)

func TestReadName(t *testing.T) {
	if got, ok := ReadName(&Device{Value: "edge"}); !ok || got != "edge" {
		t.Fatal(got, ok)
	}
	for _, v := range []any{nil, 23, Device{Value: "value"}} {
		if _, ok := ReadName(v); ok {
			t.Fatal("unexpected method set", v)
		}
	}
	var d *Device
	var n Namer = d
	if n == nil {
		t.Fatal("typed nil is not nil interface")
	}
	if got, ok := ReadName(n); !ok || got != "(nil)" {
		t.Fatal(got, ok)
	}
}

func Example() {
	name, ok := ReadName(&Device{Value: "edge"})
	fmt.Println(name, ok)
	// Output:
	// edge true
}
