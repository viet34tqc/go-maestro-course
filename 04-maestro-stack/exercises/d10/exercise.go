//go:build exercise

package main

import (
	"errors"
	"fmt"
)

type Snapshot struct {
	Version  string
	Clusters map[string]string
	Routes   map[string]string
}
type Plane struct {
	Active       Snapshot
	LastRejected string
}

func (p *Plane) Publish(next Snapshot) error { panic("exercise not implemented") }
func main() {
	p := &Plane{}
	_ = p.Publish(Snapshot{"v1", map[string]string{"rpc": "localhost:9000"}, map[string]string{"/": "rpc"}})
	fmt.Println(p.Active.Version)
}

var (
	_ = errors.New
	_ = fmt.Sprint
)
