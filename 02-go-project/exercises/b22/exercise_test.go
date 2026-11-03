//go:build exercise

package main

import (
	"errors"
	"testing"
)

func TestTranslate(t *testing.T) {
	for _, tc := range []struct{ lang, key, name, want string }{{"vi", "hello", "Lan", "Xin chào Lan"}, {"en", "hello", "Go", "Hello Go"}, {"vi", "ready", "", "Ready"}, {"fr", "ready", "", "Ready"}, {"../../etc", "hello", "X", "Hello X"}} {
		got, err := Translate(tc.lang, tc.key, tc.name)
		if got != tc.want || err != nil {
			t.Fatal(tc, got, err)
		}
	}
	if _, err := Translate("vi", "unknown", ""); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
}
