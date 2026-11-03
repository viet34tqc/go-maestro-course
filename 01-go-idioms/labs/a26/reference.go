// Package a26 demonstrates Time, duration, epoch, timezone và injected clock.
package a26

import (
	"fmt"
	"time"
)

func DayWindow(now func() time.Time, loc *time.Location) (time.Time, time.Time, error) {
	if now == nil || loc == nil {
		return time.Time{}, time.Time{}, fmt.Errorf("nil clock or location")
	}
	current := now().In(loc)
	y, m, d := current.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1), nil
}
func Epoch(value int64, unit string) (time.Time, error) {
	switch unit {
	case "s":
		return time.Unix(value, 0).UTC(), nil
	case "ms":
		return time.UnixMilli(value).UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("unknown epoch unit %q", unit)
	}
}
