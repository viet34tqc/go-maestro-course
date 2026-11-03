// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Patch struct {
	Present, Null bool
	Value         int
}

// ApplyLegacy encodes an explicit migration contract: missing keeps, null clears.
func ApplyLegacy(current int, p Patch) (int, error) {
	if !p.Present {
		return current, nil
	}
	if p.Null {
		return 0, nil
	}
	if p.Value < 0 {
		return current, errors.New("negative value")
	}
	return p.Value, nil
}

type Save func(int) error

func Update(current int, p Patch, save Save) error {
	next, err := ApplyLegacy(current, p)
	if err != nil {
		return err
	}
	if next == current {
		return nil
	}
	return save(next)
}

func main() { n, err := ApplyLegacy(7, Patch{Present: true, Value: 0}); fmt.Println(n, err) }
