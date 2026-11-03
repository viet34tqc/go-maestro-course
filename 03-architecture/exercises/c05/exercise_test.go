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
	verify := func(token string) (Identity, error) {
		if token != "valid" {
			return Identity{}, errors.New("invalid token")
		}
		return Identity{"u", "t", []string{"read"}}, nil
	}
	if _, err := Authorize("valid", "t", "read", verify); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{{"forged", "t", "read"}, {"valid", "other", "read"}, {"valid", "t", "write"}} {
		if _, err := Authorize(c[0], c[1], c[2], verify); err == nil {
			t.Fatal("authorization accepted", c)
		}
	}
}
