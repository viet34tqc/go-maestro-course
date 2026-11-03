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

func (p *Plane) Publish(next Snapshot) error {
	if next.Version == "" || next.Version == p.Active.Version {
		return errors.New("version")
	}
	for path, cluster := range next.Routes {
		if path == "" || next.Clusters[cluster] == "" {
			p.LastRejected = next.Version
			return errors.New("missing dependency")
		}
	}
	copy := Snapshot{Version: next.Version, Clusters: map[string]string{}, Routes: map[string]string{}}
	for k, v := range next.Clusters {
		copy.Clusters[k] = v
	}
	for k, v := range next.Routes {
		copy.Routes[k] = v
	}
	p.Active = copy
	return nil
}
func main() {
	p := &Plane{}
	_ = p.Publish(Snapshot{"v1", map[string]string{"rpc": "localhost:9000"}, map[string]string{"/": "rpc"}})
	fmt.Println(p.Active.Version)
}
