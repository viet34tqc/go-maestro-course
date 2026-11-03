package main

import (
	"fmt"
	"strings"
)

func Owner(path string) string {
	p := strings.TrimPrefix(path, "./")
	if strings.Contains(p, "..") {
		return "unknown"
	}
	parts := strings.Split(p, "/")
	if len(parts) < 3 || parts[0] != "modules" {
		return "unknown"
	}
	if parts[1] == "infra" {
		return "infra"
	}
	if parts[1] != "core" {
		return "unknown"
	}
	switch parts[2] {
	case "broadband", "access", "reporting", "techtoolbox", "batchfw":
		return parts[2]
	case "pkg":
		return "shared"
	}
	return "unknown"
}
func main() { fmt.Println(Owner("modules/core/reporting/pb/reporting.proto")) }
