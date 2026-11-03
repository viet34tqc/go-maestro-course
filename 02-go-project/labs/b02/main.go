package main

import (
	"errors"
	"fmt"
	"net/http"
)

type Lookup func(string) (string, error)

func Build(lookup Lookup) (http.Handler, error) {
	if lookup == nil {
		return nil, errors.New("missing lookup")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value, err := lookup(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "lookup failed", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, value)
	}), nil
}
func main() {
	h, err := Build(func(id string) (string, error) { return "device:" + id, nil })
	fmt.Printf("handler=%t error=%v\n", h != nil, err)
}
