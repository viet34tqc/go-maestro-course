// Package a18 demonstrates Primitive types, conversion và type assertion.
package a18

import (
	"fmt"
	"strconv"
)

func ParsePort(value any) (uint16, error) {
	var n int64
	switch v := value.(type) {
	case int:
		n = int64(v)
	case int64:
		n = v
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid port: %w", err)
		}
		n = parsed
	default:
		return 0, fmt.Errorf("unsupported port type %T", value)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port outside 1..65535: %d", n)
	}
	return uint16(n), nil
}
