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
	if id.Tenant == "" {
		return errors.New("unauthenticated")
	}
	if id.Tenant != resource.Tenant {
		return errors.New("forbidden")
	}
	allowed := map[string]map[string]bool{"viewer": {"read": true}, "operator": {"read": true, "reboot": true}}
	for _, role := range id.Roles {
		if allowed[role][permission] {
			return nil
		}
	}
	return errors.New("forbidden")
}
func main() { fmt.Println(Authorize(Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot")) }
