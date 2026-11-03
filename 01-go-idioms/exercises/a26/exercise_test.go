//go:build exercise

package a26

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestTime(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		date  string
		hours time.Duration
	}{{"2025-03-09T12:00:00Z", 23}, {"2025-11-02T12:00:00Z", 25}, {"2025-02-10T12:00:00Z", 24}} {
		fixed, err := time.Parse(time.RFC3339, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		a, b, err := DayWindow(func() time.Time { calls++; return fixed }, loc)
		if err != nil || calls != 1 || a.Hour() != 0 || b.Hour() != 0 || b.Sub(a) != tc.hours*time.Hour || a.Location() != loc {
			t.Fatal(tc, a, b, err, calls)
		}
		if fixed.Before(a) || !fixed.Before(b) {
			t.Fatal("outside day")
		}
	}
	expected := time.Unix(1700000000, 123000000).UTC()
	got, err := Epoch(1700000000123, "ms")
	if err != nil || !got.Equal(expected) || got.Location() != time.UTC {
		t.Fatal(got, err)
	}
	got, err = Epoch(-1, "ms")
	if err != nil || got.UnixMilli() != -1 {
		t.Fatal(got, err)
	}
	got, err = Epoch(1700000000, "s")
	if err != nil || got.Unix() != 1700000000 {
		t.Fatal(got, err)
	}
	if _, err := Epoch(1, "minutes"); err == nil {
		t.Fatal("unit accepted")
	}
	if _, _, err := DayWindow(nil, time.UTC); err == nil {
		t.Fatal("nil clock")
	}
	if _, _, err := DayWindow(time.Now, nil); err == nil {
		t.Fatal("nil loc")
	}
	fixed := time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC)
	west := time.FixedZone("west", -5*3600)
	a, _, err := DayWindow(func() time.Time { return fixed }, west)
	if err != nil || a.Day() != 31 || a.Month() != time.December || a.Year() != 2024 {
		t.Fatal(a, err)
	}
}
