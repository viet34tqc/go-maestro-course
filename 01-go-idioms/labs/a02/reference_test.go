package a02

import (
	"fmt"
	"testing"
)

func TestClone(t *testing.T) {
	d := Device{Name: "old", Tags: []string{"a"}}
	c := Clone(d)
	c.Rename("new")
	c.Tags[0] = "b"
	if d.Name != "old" || d.Tags[0] != "a" || c.Name != "new" {
		t.Fatal(d, c)
	}
	if c := Clone(Device{}); c.Name != "" || len(c.Tags) != 0 {
		t.Fatal(c)
	}
}

func Example() {
	d := Device{Name: "old"}
	c := Clone(d)
	c.Rename("new")
	fmt.Println(d.Name, c.Name)
	// Output:
	// old new
}
