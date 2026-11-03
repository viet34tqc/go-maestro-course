// Package a23 demonstrates Strings, byte, rune, UTF-8 và parsing.
package a23

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var labelPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

func ParseLabel(raw string) (string, uint16, error) {
	if !utf8.ValidString(raw) {
		return "", 0, fmt.Errorf("invalid UTF-8")
	}
	name, port, ok := strings.Cut(strings.TrimSpace(raw), ":")
	if !ok || !labelPattern.MatchString(name) {
		return "", 0, fmt.Errorf("invalid label")
	}
	for _, c := range port {
		if c < '0' || c > '9' {
			return "", 0, fmt.Errorf("invalid decimal port")
		}
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return "", 0, fmt.Errorf("invalid port %q", port)
	}
	return strings.ToLower(name), uint16(n), nil
}
func PrefixRunes(s string, n int) (string, error) {
	if n < 0 || !utf8.ValidString(s) {
		return "", fmt.Errorf("invalid prefix input")
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i], nil
		}
		count++
	}
	return s, nil
}
