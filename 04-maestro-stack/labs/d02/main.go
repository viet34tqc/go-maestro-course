package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Limit *int `json:"limit,omitempty"`
}

func DecodePatch(data []byte) (Patch, error) {
	var p Patch
	if err := json.Unmarshal(data, &p); err != nil {
		return Patch{}, err
	}
	if p.Limit != nil && *p.Limit < 0 {
		return Patch{}, fmt.Errorf("limit must be non-negative")
	}
	return p, nil
}
func main() { p, _ := DecodePatch([]byte(`{"limit":0}`)); fmt.Println(p.Limit != nil, *p.Limit) }
