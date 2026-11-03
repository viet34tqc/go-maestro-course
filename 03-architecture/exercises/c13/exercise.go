// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Snapshot struct {
	Name string
	Tags []string
	Rate int
}
type Summary struct {
	Name string
	Tags []string
}
type Fetch func(tenant, device string) (Snapshot, error)

func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error) {
	panic("exercise not implemented")
}

func main() {
	s, n, err := LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{"router", []string{"online"}, 100}, nil })
	fmt.Println(s, n, err)
}
