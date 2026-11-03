// Package a17 demonstrates Syntax, variables, scope và control flow.
package a17

type Summary struct {
	Up, Down, Unknown int
	FirstUp           int
}

func Summarize(statuses []string) Summary {
	result := Summary{FirstUp: -1}
	for i, state := range statuses {
		switch state {
		case "up":
			result.Up++
			if result.FirstUp == -1 {
				result.FirstUp = i
			}
		case "down":
			result.Down++
		default:
			result.Unknown++
		}
	}
	return result
}
