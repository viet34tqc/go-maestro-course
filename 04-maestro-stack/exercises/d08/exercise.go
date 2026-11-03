//go:build exercise

package main

import (
	"errors"
	"fmt"
)

type Identity struct {
	Tenant string
	Roles  []string
}
type Resource struct{ Tenant string }

func Authorize(id Identity, resource Resource, permission string) error {
	panic("exercise not implemented")
}
func main() { fmt.Println(Authorize(Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot")) }

var (
	_ = errors.New
	_ = fmt.Sprint
)
