//go:build exercise

package main

import "testing"
import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	busy := fmt.Errorf("load: %w", &UpstreamError{"ao", "busy", 503, true, true})
	if !RetryUpstream(busy, true, 1, 3) {
		t.Fatal("wrapped transient lost")
	}
	if RetryUpstream(busy, false, 1, 3) || RetryUpstream(busy, true, 3, 3) {
		t.Fatal("unsafe retry")
	}
	permanent := &UpstreamError{"cc", "validation", 503, false, false}
	if RetryUpstream(permanent, true, 1, 3) {
		t.Fatal("status alone caused retry")
	}
	if RetryUpstream(errors.New("temporary busy 503"), true, 1, 3) || RetryUpstream(nil, true, 1, 3) {
		t.Fatal("unstructured error retried")
	}
	var typedNil *UpstreamError
	if RetryUpstream(typedNil, true, 1, 3) {
		t.Fatal("typed nil retry")
	}
}
