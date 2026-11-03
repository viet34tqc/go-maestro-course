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
	panic("exercise not implemented")
}

func main() {
	v, err := DecodeFlag([]byte(`{"enabled":false}`))
	fmt.Println(v.Present, v.Null, v.Value, err)
}
