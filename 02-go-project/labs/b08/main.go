package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Result struct {
	Name string
	Err  error
}

func Check(results []Result) error {
	if len(results) == 0 {
		return errors.New("no gates executed")
	}
	seen := map[string]bool{}
	var failed []string
	for _, r := range results {
		if strings.TrimSpace(r.Name) == "" || seen[r.Name] {
			return errors.New("invalid or duplicate gate")
		}
		seen[r.Name] = true
		if r.Err != nil {
			failed = append(failed, r.Name)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	sort.Strings(failed)
	return fmt.Errorf("failed gates: %s", strings.Join(failed, ", "))
}
func main() { fmt.Println(Check([]Result{{Name: "vet"}, {Name: "tests"}})) }
