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
	state := map[string]int{}
	out := []string{}
	var visit func(string) error
	visit = func(name string) error {
		if state[name] == 1 {
			return errors.New("dependency cycle")
		}
		if state[name] == 2 {
			return nil
		}
		d, ok := all[name]
		if !ok {
			return fmt.Errorf("missing descriptor %s", name)
		}
		state[name] = 1
		deps := append([]string(nil), d.Imports...)
		sort.Strings(deps)
		for _, dep := range deps {
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[name] = 2
		out = append(out, name)
		return nil
	}
	if err := visit(root); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	v, err := DescriptorOrder("api", map[string]Descriptor{"api": {Imports: []string{"base"}}, "base": {}})
	fmt.Println(v, err)
}
