//go:build exercise

package main

import "testing"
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

func TestContracts(t *testing.T) {
	v, err := DecodeContract([]byte(`{"tenant":"t","limit":1}`))
	if err != nil || v.Limit != 1 {
		t.Fatal(v, err)
	}
	for _, raw := range []string{`{"tenant":"t","limit":101}`, `{"tenant":"t","limit":0}`, `{"limit":1}`, `{"tenant":"t","limit":1,"typo":true}`, `{"tenant":"t","limit":1} {}`, `null`} {
		if _, err := DecodeContract([]byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
