package a20

import (
	"fmt"
	"testing"
)

func TestPresence(t *testing.T) {
	if err := ValidateName("ok"); err != nil {
		t.Fatal("typed nil error", err)
	}
	if err := ValidateName(""); err == nil {
		t.Fatal("missing validation")
	}
	base := Settings{Enabled: true, Tags: []string{"old"}}
	got := Apply(base, Patch{})
	got.Tags[0] = "new"
	if !got.Enabled || base.Tags[0] != "old" {
		t.Fatal("absent field or alias bug")
	}
	off := false
	empty := []string{}
	got = Apply(base, Patch{Enabled: &off, Tags: &empty})
	if got.Enabled || got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal(got)
	}
	var absent []string
	got = Apply(base, Patch{Tags: &absent})
	if got.Tags != nil {
		t.Fatal("nil not preserved")
	}
	tags := []string{"x"}
	got = Apply(base, Patch{Tags: &tags})
	got.Tags[0] = "y"
	if tags[0] != "x" {
		t.Fatal("patch slice shared")
	}
	if Apply(Settings{}, Patch{}).Tags != nil {
		t.Fatal("zero nil changed")
	}
}

func Example() {
	off := false
	s := Apply(Settings{Enabled: true}, Patch{Enabled: &off})
	fmt.Println(s.Enabled, s.Tags == nil)
	var e *ValidationError
	var err error = e
	fmt.Println(e == nil, err == nil)
	// Output:
	// false true
	// true false
}

func TestEmptyBasePreserved(t *testing.T) {
	got := Apply(Settings{Tags: []string{}}, Patch{})
	if got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal("non-nil empty became nil")
	}
}
