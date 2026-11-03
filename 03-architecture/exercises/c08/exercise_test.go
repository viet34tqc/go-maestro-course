//go:build exercise

package main

import "testing"
import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	cases := []struct {
		method       string
		key          bool
		failure      Failure
		attempt, max int
		want         bool
	}{
		{"GET", false, Failure{true, true}, 1, 3, true}, {"POST", false, Failure{true, true}, 1, 3, false},
		{"POST", true, Failure{true, true}, 1, 3, true}, {"GET", false, Failure{false, false}, 1, 3, false},
		{"GET", false, Failure{true, false}, 3, 3, false}, {"GET", false, Failure{true, false}, 0, 3, false},
	}
	for _, c := range cases {
		if got := ShouldRetry(c.method, c.key, c.failure, c.attempt, c.max); got != c.want {
			t.Fatalf("%+v got %v", c, got)
		}
	}
}
