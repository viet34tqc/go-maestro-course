//go:build exercise

package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTenantQuery(t *testing.T) {
	q, args, err := TenantQuery("a' OR true --", 5, 10)
	if err != nil || strings.Contains(q, "OR true") || !strings.Contains(q, "tenant_id = $1") || !strings.Contains(q, "id > $2") || !strings.Contains(q, "ORDER BY id LIMIT $3") || !reflect.DeepEqual(args, []any{"a' OR true --", int64(5), 10}) {
		t.Fatal(q, args, err)
	}
	for _, tc := range []struct {
		tenant string
		after  int64
		limit  int
	}{{"", 0, 1}, {"  ", 0, 1}, {"a", -1, 1}, {"a", 0, 0}, {"a", 0, 101}} {
		if _, _, err := TenantQuery(tc.tenant, tc.after, tc.limit); err == nil {
			t.Fatal(tc)
		}
	}
}
