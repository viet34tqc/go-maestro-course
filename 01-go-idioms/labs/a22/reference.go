// Package a22 demonstrates Maps: initialization, lookup, ordering và sharing.
package a22

import (
	"sort"
)

type Count struct {
	Key   string
	Value int
}

func Increment(counts map[string]int, key string) map[string]int {
	if counts == nil {
		counts = make(map[string]int)
	}
	counts[key]++
	return counts
}
func Snapshot(counts map[string]int) []Count {
	out := make([]Count, 0, len(counts))
	for k, v := range counts {
		out = append(out, Count{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
func Without(counts map[string]int, key string) map[string]int {
	out := make(map[string]int, len(counts))
	for k, v := range counts {
		if k != key {
			out[k] = v
		}
	}
	return out
}
