// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"net/http"
)

type Lookup func(string) (string, error)

func Build(lookup Lookup) (http.Handler, error) { panic("exercise not implemented") }
func main() {
	h, err := Build(func(id string) (string, error) { return "device:" + id, nil })
	fmt.Printf("handler=%t error=%v\n", h != nil, err)
}
