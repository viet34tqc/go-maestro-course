//go:build exercise

package a10

import (
	"testing"
)

func TestEmbedding(t *testing.T) {
	r, err := NewRequest("acme", "/devices")
	if err != nil {
		t.Fatal(err)
	}
	if r.Tenant != "acme" || r.Label() != "request/acme/devices" || r.Metadata.Label() != "meta/acme" {
		t.Fatal(r)
	}
	for _, x := range [][2]string{{"", "/x"}, {"t", ""}, {"t", "relative"}} {
		if _, err := NewRequest(x[0], x[1]); err == nil {
			t.Fatal(x)
		}
	}
}
