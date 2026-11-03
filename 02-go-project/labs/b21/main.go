package main

import (
	"errors"
	"fmt"
)

func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error) {
	switch phase {
	case "expand":
		return []string{"ADD nullable column", "deploy dual-write"}, nil
	case "backfill":
		return []string{"batch update missing values", "verify no missing values"}, nil
	case "contract":
		if oldReaders || !backfilled {
			return nil, errors.New("contract unsafe")
		}
		return []string{"set NOT NULL", "drop old column"}, nil
	default:
		return nil, errors.New("unknown phase")
	}
}

func main() { p, err := MigrationPlan("contract", false, true); fmt.Println(p, err) }
