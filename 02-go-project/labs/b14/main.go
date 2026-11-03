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
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tenant, _ := ctx.Value(tenantKey{}).(string)
	if strings.TrimSpace(tenant) == "" {
		return "", ErrTenant
	}
	if lookup == nil {
		return "", errors.New("lookup required")
	}
	child, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	result, err := lookup(child, tenant)
	if err != nil {
		return "", fmt.Errorf("resolve tenant: %w", err)
	}
	if err := child.Err(); err != nil {
		return "", err
	}
	return result, nil
}

func main() {
	ctx := WithTenant(context.Background(), "demo")
	name, err := ResolveTenant(ctx, func(ctx context.Context, tenant string) (string, error) { return "tenant:" + tenant, ctx.Err() })
	fmt.Println(name, err)
}
