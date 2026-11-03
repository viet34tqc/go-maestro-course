package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrMissing = errors.New("missing")
var ErrConflict = errors.New("conflict")

func Status(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrMissing):
		return http.StatusNotFound
	case errors.Is(err, ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
func main() { fmt.Println(Status(fmt.Errorf("lookup device: %w", ErrMissing))) }
