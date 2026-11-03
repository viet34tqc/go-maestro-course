// Starter: implement the target function; supporting code is provided.
package main

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")
var ErrConflict = errors.New("conflict")

func Status(err error) int { panic("exercise not implemented") }
func main()                { fmt.Println(Status(fmt.Errorf("lookup device: %w", ErrMissing))) }
