//go:build exercise

package main

import (
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	s, err := IncidentSummary(strings.NewReader("{\"level\":\"INFO\",\"duration_ms\":5}\n{\"level\":\"ERROR\",\"duration_ms\":12}\n"))
	if s != (Summary{2, 1, 12}) || err != nil {
		t.Fatal(s, err)
	}
	for _, raw := range []string{"{", `{"duration_ms":-1}`, strings.Repeat("x", 70000)} {
		if _, err := IncidentSummary(strings.NewReader(raw)); err == nil {
			t.Fatal("wanted parse/size error")
		}
	}
	s, err = IncidentSummary(strings.NewReader(""))
	if s != (Summary{}) || err != nil {
		t.Fatal(s, err)
	}
}
