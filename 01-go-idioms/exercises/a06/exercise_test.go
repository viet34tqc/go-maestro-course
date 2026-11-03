//go:build exercise

package a06

import (
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	c, err := NewClient()
	if err != nil || c.Timeout() != time.Second || c.Name() != "default" {
		t.Fatal(c, err)
	}
	c, err = NewClient(WithName("edge"), WithTimeout(2*time.Second), WithTimeout(3*time.Second))
	if err != nil || c.Name() != "edge" || c.Timeout() != 3*time.Second {
		t.Fatal(c, err)
	}
	for _, o := range []Option{nil, WithTimeout(0), WithName("")} {
		if _, err := NewClient(o); err == nil {
			t.Fatal("invalid option")
		}
	}
}
