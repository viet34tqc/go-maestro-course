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

type Identity struct {
	Subject, Tenant string
	Roles           []string
}
type Verifier func(string) (Identity, error)

func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error) {
	panic("exercise not implemented")
}

func main() {
	id, err := Authorize("opaque", "t1", "read", func(string) (Identity, error) { return Identity{"u1", "t1", []string{"read"}}, nil })
	fmt.Println(id.Subject, err)
}
