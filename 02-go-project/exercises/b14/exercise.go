package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type tenantKey struct{}

func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

var ErrTenant = errors.New("tenant required")

func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error) {
	panic("exercise not implemented")
}

func main() {
	ctx := WithTenant(context.Background(), "demo")
	name, err := ResolveTenant(ctx, func(ctx context.Context, tenant string) (string, error) { return "tenant:" + tenant, ctx.Err() })
	fmt.Println(name, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
	_ = time.Second
)
