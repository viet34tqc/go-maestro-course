package a09

import (
	"fmt"
	"testing"
)

func TestTenantID(t *testing.T) {
	id, err := ParseTenantID("  acme  ")
	if err != nil || id.String() != "acme" {
		t.Fatal(id, err)
	}
	var legacy LegacyTenantID = id
	if legacy != id {
		t.Fatal("alias identity")
	}
	for _, s := range []string{"", "  ", "\t\n"} {
		if _, err := ParseTenantID(s); err == nil {
			t.Fatal("blank accepted")
		}
	}
}

func Example() {
	id, _ := ParseTenantID(" acme ")
	var old LegacyTenantID = id
	fmt.Println(old.String())
	// Output:
	// acme
}
