//go:build exercise

package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Limit *int `json:"limit,omitempty"`
}

func DecodePatch(data []byte) (Patch, error) { panic("exercise not implemented") }
func main()                                  { p, _ := DecodePatch([]byte(`{"limit":0}`)); fmt.Println(p.Limit != nil, *p.Limit) }

var (
	_ = json.Valid
	_ = fmt.Sprint
)
