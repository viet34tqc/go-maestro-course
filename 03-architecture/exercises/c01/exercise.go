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
	Version int
	Routes  map[string]string
}
type Plane struct{ Active Snapshot }

// ApplySnapshot models validation before publication, not the xDS wire protocol.
func ApplySnapshot(p *Plane, next Snapshot) error {
	panic("exercise not implemented")
}

func main() {
	p := &Plane{}
	err := ApplySnapshot(p, Snapshot{1, map[string]string{"/v1": "backend"}})
	fmt.Println(p.Active.Routes["/v1"], err)
}
