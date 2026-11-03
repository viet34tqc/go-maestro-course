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
	if next.Version <= p.Active.Version {
		return errors.New("stale version")
	}
	copyRoutes := make(map[string]string, len(next.Routes))
	for path, target := range next.Routes {
		if path == "" || target == "" {
			return errors.New("invalid route")
		}
		copyRoutes[path] = target
	}
	p.Active = Snapshot{Version: next.Version, Routes: copyRoutes}
	return nil
}

func main() {
	p := &Plane{}
	err := ApplySnapshot(p, Snapshot{1, map[string]string{"/v1": "backend"}})
	fmt.Println(p.Active.Routes["/v1"], err)
}
