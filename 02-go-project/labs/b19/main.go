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
	if goWork != "" && goWork != "off" {
		return Plan{}, errors.New("isolated verification requires GOWORK=off")
	}
	if strings.ContainsAny(localReplace, "\n\r") {
		return Plan{}, errors.New("invalid replace")
	}
	if localReplace != "" {
		return Plan{}, errors.New("local replace is not reproducible in isolated CI")
	}
	return Plan{Work: "off", Commands: []string{"go mod verify", "go vet ./...", "go test ./..."}}, nil
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }
