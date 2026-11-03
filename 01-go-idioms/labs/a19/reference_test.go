package a19

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCallbacks(t *testing.T) {
	seq := NewSequence(4)
	other := NewSequence(4)
	if seq() != 4 || seq() != 5 || other() != 4 {
		t.Fatal("closure state leaked")
	}
	l := Labeler{Prefix: "a:"}
	bound := l.Label
	l.Prefix = "b:"
	if bound("x") != "a:x" {
		t.Fatal("value receiver was not captured")
	}
	sentinel := errors.New("stop")
	calls := 0
	got, err := MapLabels(func(s string) (string, error) {
		calls++
		if s == "bad" {
			return "", sentinel
		}
		return strings.ToUpper(s), nil
	}, "ok", "bad", "later")
	if got != nil || !errors.Is(err, sentinel) || calls != 2 {
		t.Fatal(got, err, calls)
	}
	got, err = MapLabels(func(s string) (string, error) { return s + "!", nil }, "a", "b")
	if err != nil || !reflect.DeepEqual(got, []string{"a!", "b!"}) {
		t.Fatal(got, err)
	}
	got, err = MapLabels(func(s string) (string, error) { return s, nil })
	if err != nil || got == nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := MapLabels(nil); err == nil {
		t.Fatal("nil callback accepted")
	}
}

func Example() {
	next := NewSequence(10)
	fmt.Println(next(), next())
	l := Labeler{Prefix: "dev:"}
	f := l.Label
	l.Prefix = "new:"
	fmt.Println(f("42"))
	// Output:
	// 10 11
	// dev:42
}
