//go:build exercise

package main

import (
	"fmt"
	"strings"
)

func Owner(path string) string { panic("exercise not implemented") }
func main()                    { fmt.Println(Owner("modules/core/reporting/pb/reporting.proto")) }

var (
	_ = fmt.Sprint
	_ = strings.Split
)
