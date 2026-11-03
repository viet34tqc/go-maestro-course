// Package a19 demonstrates Functions, closures, method values và callback injection.
package a19

import (
	"fmt"
)

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string { return l.Prefix + s }
func NewSequence(start int) func() int  { return func() int { n := start; start++; return n } }
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	if normalize == nil {
		return nil, fmt.Errorf("nil normalizer")
	}
	out := make([]string, 0, len(inputs))
	for i, s := range inputs {
		v, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
		out = append(out, v)
	}
	return out, nil
}
