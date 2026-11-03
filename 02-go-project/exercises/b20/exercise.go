package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	panic("exercise not implemented")
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
