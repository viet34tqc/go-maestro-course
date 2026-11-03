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

type Backend func(string) (string, error)

func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	if tenant == "" {
		return "", errors.New("tenant required")
	}
	if enabled[tenant] {
		return modern(key)
	}
	return legacy(key)
}

func main() {
	v, err := RouteMigration("pilot", "device", map[string]bool{"pilot": true}, func(string) (string, error) { return "old", nil }, func(string) (string, error) { return "new", nil })
	fmt.Println(v, err)
}
