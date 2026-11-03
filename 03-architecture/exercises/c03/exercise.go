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
	panic("exercise not implemented")
}

func main() { d, err := MapDevice(UpstreamDevice{"r1", "100"}); fmt.Println(d, err) }
