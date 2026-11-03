package main

import (
	"fmt"
	"strings"
)

// Normalize lowercases Unicode and trims surrounding Unicode whitespace.
func Normalize(s string) string { return strings.TrimSpace(strings.ToLower(s)) }
func main()                     { fmt.Printf("%q\n", Normalize(" Device-A ")) }
