//go:build exercise

package main

import "testing"
import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	cases := []struct {
		raw  string
		want OptionalBool
	}{{`{}`, OptionalBool{}}, {`{"enabled":null}`, OptionalBool{Present: true, Null: true}}, {`{"enabled":false}`, OptionalBool{Present: true}}, {`{"enabled":true}`, OptionalBool{Present: true, Value: true}}}
	for _, c := range cases {
		got, err := DecodeFlag([]byte(c.raw))
		if err != nil || got != c.want {
			t.Fatalf("%s: %+v %v", c.raw, got, err)
		}
	}
	for _, raw := range []string{`null`, `[]`, `{"enabled":"false"}`, `{"enabled":0}`, `{`} {
		if _, err := DecodeFlag([]byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
