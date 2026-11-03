package a04

import (
	"fmt"
	"testing"
	"time"
)

func TestRegistry(t *testing.T) {
	if _, err := NewRegistry(nil); err == nil {
		t.Fatal("nil dependency")
	}
	now := time.Unix(100, 0)
	r, err := NewRegistry(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Register("1", "edge"); err != nil {
		t.Fatal(err)
	}
	if err = r.Register("1", "other"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err = r.Register("", "x"); err == nil {
		t.Fatal("empty id")
	}
	e, ok := r.Lookup("1")
	if !ok || e.Name != "edge" || !e.CreatedAt.Equal(now) {
		t.Fatal(e, ok)
	}
	if _, ok = r.Lookup("missing"); ok {
		t.Fatal("missing id")
	}
}

func Example() {
	r, _ := NewRegistry(func() time.Time { return time.Unix(100, 0) })
	_ = r.Register("1", "edge")
	e, _ := r.Lookup("1")
	fmt.Println(e.Name, e.CreatedAt.Unix())
	// Output:
	// edge 100
}

func TestProviderIdentity(t *testing.T) {
	r, _ := NewRegistry(func() time.Time { return time.Unix(100, 0) })
	p := NewProvider("cc", "CloudCheck")
	if err := r.RegisterProvider(p); err != nil {
		t.Fatal(err)
	}
	e, ok := r.Lookup(p.ID())
	if !ok || e.Name != "CloudCheck" {
		t.Fatal(e, ok)
	}
	if err := r.RegisterProvider(p); err == nil {
		t.Fatal("duplicate identity")
	}
	if err := r.RegisterProvider(nil); err == nil {
		t.Fatal("nil provider")
	}
}
