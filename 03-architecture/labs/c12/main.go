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
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var req Request
	if err := dec.Decode(&req); err != nil {
		return Request{}, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Request{}, errors.New("trailing JSON")
	}
	if req.Tenant == "" || req.Limit < 1 || req.Limit > 100 {
		return Request{}, errors.New("invalid request")
	}
	return req, nil
}

func main() { v, err := DecodeContract([]byte(`{"tenant":"t","limit":10}`)); fmt.Println(v, err) }
