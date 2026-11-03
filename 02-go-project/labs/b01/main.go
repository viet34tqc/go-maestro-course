package main

import (
	"example.com/go-maestro/project/labs/b01/internal/domain"
	"fmt"
	"strings"
)

func Label(raw string) (string, error) {
	name, err := domain.NewName(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	return "device:" + string(name), nil
}
func main() { v, err := Label(" edge-1 "); fmt.Println(v, err) }
