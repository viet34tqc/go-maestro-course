// Package a08 contains an intentionally unfinished student exercise.
package a08

type Endpoint struct{ raw string }

func (e Endpoint) String() string { return e.raw }

func NewEndpoint(raw string) (Endpoint, error) {
	panic("exercise not implemented")
}
