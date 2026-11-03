package a13

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWrapping(t *testing.T) {
	v, err := Load("1", func(string) (string, error) { return "ok", nil })
	if err != nil || v != "ok" {
		t.Fatal(v, err)
	}
	_, err = Load("1", func(string) (string, error) { return "", ErrMissing })
	if !errors.Is(err, ErrMissing) || !strings.Contains(err.Error(), "load") {
		t.Fatal(err)
	}
	root := &SourceError{Source: "db"}
	_, err = Load("2", func(string) (string, error) { return "partial", root })
	var target *SourceError
	if !errors.As(err, &target) || target != root {
		t.Fatal(err)
	}
	if _, err = Load("1", nil); err == nil {
		t.Fatal("nil fetch")
	}
}

func Example() {
	_, err := Load("1", func(string) (string, error) { return "", ErrMissing })
	fmt.Println(errors.Is(err, ErrMissing))
	// Output:
	// true
}
