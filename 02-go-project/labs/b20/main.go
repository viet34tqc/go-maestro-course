package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return "", nil, errors.New("invalid tenant/cursor/limit")
	}
	return "SELECT id, name FROM course_devices WHERE tenant_id = $1 AND id > $2 ORDER BY id LIMIT $3", []any{tenant, after, limit}, nil
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }
