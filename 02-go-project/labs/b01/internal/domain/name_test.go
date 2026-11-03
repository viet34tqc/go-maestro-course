package domain

import "testing"

func TestNewName(t *testing.T) {
	if _, err := NewName(""); err == nil {
		t.Fatal("empty accepted")
	}
	if n, err := NewName("edge"); err != nil || n != "edge" {
		t.Fatalf("%q %v", n, err)
	}
}
