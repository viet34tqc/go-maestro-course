// Educational standard-library model; see lesson for integration limits.
package main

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

type Descriptor struct {
	Name    string
	Imports []string
}

// DescriptorOrder models dependency closure, not protobuf parsing.
func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := DescriptorOrder("api", map[string]Descriptor{"api": {Imports: []string{"base"}}, "base": {}})
	fmt.Println(v, err)
}
