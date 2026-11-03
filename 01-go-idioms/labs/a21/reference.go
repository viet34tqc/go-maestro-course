// Package a21 demonstrates Arrays, slices, backing arrays và ownership.
package a21

import (
	"fmt"
)

func WindowCopy(src []int, start, end int, tail ...int) ([]int, error) {
	if start < 0 || end < start || end > len(src) {
		return nil, fmt.Errorf("invalid window [%d:%d] for len %d", start, end, len(src))
	}
	out := make([]int, end-start, len(src[start:end])+len(tail))
	copy(out, src[start:end])
	out = append(out, tail...)
	return out, nil
}
