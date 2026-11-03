//go:build exercise

package main

import (
	"testing"
)

func TestOwner(t *testing.T) {
	for _, x := range []struct{ p, w string }{{"modules/core/access/pb/status.proto", "access"}, {"modules/core/pkg/client.go", "shared"}, {"modules/infra/control/server.go", "infra"}, {"modules/core/accessory/a.go", "unknown"}, {"../modules/core/access/a.go", "unknown"}, {"apiSpecs/src/a.yaml", "unknown"}} {
		if got := Owner(x.p); got != x.w {
			t.Errorf("%q: %q want %q", x.p, got, x.w)
		}
	}
}
