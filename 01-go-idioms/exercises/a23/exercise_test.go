//go:build exercise

package a23

import (
	"testing"
)

func TestText(t *testing.T) {
	name, port, err := ParseLabel("  Edge_1:00443\n")
	if err != nil || name != "edge_1" || port != 443 {
		t.Fatal(name, port, err)
	}
	for _, s := range []string{"a:0", "a:65536", "a:+80", "a: 80", "a:80:x", "1a:80", "é:80", "a:", string([]byte{255}) + ":80"} {
		if _, _, err := ParseLabel(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, tc := range []struct {
		s    string
		n    int
		want string
	}{{"Việt", 2, "Vi"}, {"éx", 1, "é"}, {"abc", 0, ""}, {"abc", 9, "abc"}, {"", 2, ""}, {"e\u0301", 1, "e"}} {
		got, err := PrefixRunes(tc.s, tc.n)
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
	for _, tc := range []struct {
		s string
		n int
	}{{"a", -1}, {string([]byte{255}), 1}} {
		if _, err := PrefixRunes(tc.s, tc.n); err == nil {
			t.Fatal(tc)
		}
	}
}
