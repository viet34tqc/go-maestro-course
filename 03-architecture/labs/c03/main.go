// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strconv.Atoi
)

type UpstreamDevice struct {
	ID   string
	Rate string
}
type Device struct {
	ID       string
	RateMbps int
}

func MapDevice(raw UpstreamDevice) (Device, error) {
	if raw.ID == "" {
		return Device{}, errors.New("missing ID")
	}
	n, err := strconv.Atoi(raw.Rate)
	if err != nil || n < 0 {
		return Device{}, errors.New("invalid rate")
	}
	return Device{ID: raw.ID, RateMbps: n}, nil
}

func main() { d, err := MapDevice(UpstreamDevice{"r1", "100"}); fmt.Println(d, err) }
