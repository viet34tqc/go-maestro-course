//go:build exercise

package main

import (
	"fmt"
	"net/url"
	"strconv"
)

type Request struct {
	Device string
	Limit  int
}

func Bind(rawPath, rawQuery string) (Request, error) { panic("exercise not implemented") }
func main()                                          { r, _ := Bind("/v1/devices/cpe-1", "limit=20"); fmt.Println(r.Device, r.Limit) }

var (
	_ = fmt.Sprint
	_ = url.Parse
	_ = strconv.Atoi
)
