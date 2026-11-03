package a17

import (
	"fmt"
	"testing"
)

func TestSummary(t *testing.T) {
	cases := []struct {
		in   []string
		want Summary
	}{
		{nil, Summary{FirstUp: -1}}, {[]string{}, Summary{FirstUp: -1}},
		{[]string{"down", "up", "UP", "up", ""}, Summary{Up: 2, Down: 1, Unknown: 2, FirstUp: 1}},
		{[]string{"up"}, Summary{Up: 1, FirstUp: 0}},
	}
	for _, tc := range cases {
		if got := Summarize(tc.in); got != tc.want {
			t.Errorf("%v: got %+v want %+v", tc.in, got, tc.want)
		}
	}
}

func Example() {
	s := Summarize([]string{"down", "up", "unknown", "up"})
	fmt.Println(s.Up, s.Down, s.Unknown, s.FirstUp)
	// Output:
	// 2 1 1 1
}

func TestDoesNotMutateInput(t *testing.T) {
	in := []string{"UP", "up", "down"}
	Summarize(in)
	if in[0] != "UP" || in[1] != "up" || in[2] != "down" {
		t.Fatal("input changed", in)
	}
}
