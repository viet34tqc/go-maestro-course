//go:build exercise

package main

import "testing"
import (
	"errors"
	"fmt"
	"sort"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sort.Strings
)

func TestContracts(t *testing.T) {
	all := map[string]Descriptor{"api": {Imports: []string{"z", "base", "base"}}, "base": {}, "z": {Imports: []string{"base"}}}
	got, err := DescriptorOrder("api", all)
	if err != nil || fmt.Sprint(got) != "[base z api]" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err = DescriptorOrder("missing", all); err == nil {
		t.Fatal("missing dependency accepted")
	}
	all["base"] = Descriptor{Imports: []string{"api"}}
	if _, err = DescriptorOrder("api", all); err == nil {
		t.Fatal("cycle accepted")
	}
}
