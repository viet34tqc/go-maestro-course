package main

import (
	"errors"
	"fmt"
	"strings"
)

type Plan struct {
	Work     string
	Commands []string
}

func BuildPlan(goWork, localReplace string) (Plan, error) {
	panic("exercise not implemented")
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
