// Educational standard-library model; see lesson for integration limits.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
)

type Request struct {
	Tenant string `json:"tenant"`
	Limit  int    `json:"limit"`
}

func DecodeContract(raw []byte) (Request, error) {
	panic("exercise not implemented")
}

func main() { v, err := DecodeContract([]byte(`{"tenant":"t","limit":10}`)); fmt.Println(v, err) }
