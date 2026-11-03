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

func Bind(rawPath, rawQuery string) (Request, error) {
	const prefix = "/v1/devices/"
	if len(rawPath) <= len(prefix) || rawPath[:len(prefix)] != prefix {
		return Request{}, fmt.Errorf("path")
	}
	id, err := url.PathUnescape(rawPath[len(prefix):])
	if err != nil || id == "" {
		return Request{}, fmt.Errorf("device")
	}
	for _, r := range id {
		if r == '/' {
			return Request{}, fmt.Errorf("segment")
		}
	}
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Request{}, err
	}
	for k, v := range q {
		if k != "limit" || len(v) != 1 {
			return Request{}, fmt.Errorf("query")
		}
	}
	n := 10
	if q.Has("limit") {
		n, err = strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			return Request{}, fmt.Errorf("limit")
		}
	}
	return Request{id, n}, nil
}
func main() { r, _ := Bind("/v1/devices/cpe-1", "limit=20"); fmt.Println(r.Device, r.Limit) }
