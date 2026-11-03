// Educational standard-library model; see lesson for integration limits.
package main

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

type OptionalBool struct{ Present, Null, Value bool }

func DecodeFlag(raw []byte) (OptionalBool, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return OptionalBool{}, err
	}
	if object == nil {
		return OptionalBool{}, errors.New("object required")
	}
	field, ok := object["enabled"]
	if !ok {
		return OptionalBool{}, nil
	}
	if bytes.Equal(bytes.TrimSpace(field), []byte("null")) {
		return OptionalBool{Present: true, Null: true}, nil
	}
	var value bool
	if err := json.Unmarshal(field, &value); err != nil {
		return OptionalBool{}, err
	}
	return OptionalBool{Present: true, Value: value}, nil
}

func main() {
	v, err := DecodeFlag([]byte(`{"enabled":false}`))
	fmt.Println(v.Present, v.Null, v.Value, err)
}
