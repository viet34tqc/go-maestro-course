package main

import (
	"errors"
	"fmt"
)

func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error) {
	panic("exercise not implemented")
}

func main() { p, err := MigrationPlan("contract", false, true); fmt.Println(p, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
)
