//go:build exercise

package main

import "testing"
import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	in := make(chan string, 2)
	out := make(chan string, 2)
	in <- "a"
	in <- "b"
	close(in)
	if err := Forward(context.Background(), in, out); err != nil {
		t.Fatal(err)
	}
	if <-out != "a" || <-out != "b" {
		t.Fatal("order")
	}
	if _, ok := <-out; ok {
		t.Fatal("out not closed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	blocked := make(chan string)
	src := make(chan string, 1)
	src <- "x"
	done := make(chan error, 1)
	go func() { done <- Forward(ctx, src, blocked) }()
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
	if _, ok := <-blocked; ok {
		t.Fatal("closed output expected")
	}
}
