// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

var ErrMissing = errors.New("provider missing")
var ErrCapability = errors.New("capability unsupported")

type Reader interface{ Read() string }
type Provider string

func (p Provider) Read() string { return string(p) }
func ResolveFirst(names []string, providers map[string]any) (Reader, error) {
	if len(names) == 0 {
		return nil, ErrMissing
	}
	p, ok := providers[names[0]]
	if !ok {
		return nil, ErrMissing
	}
	r, ok := p.(Reader)
	if !ok {
		return nil, ErrCapability
	}
	return r, nil
}
func ResolveAll(names []string, providers map[string]any) ([]Reader, error) {
	out := []Reader{}
	registered := false
	for _, name := range names {
		p, ok := providers[name]
		if !ok {
			continue
		}
		registered = true
		if r, ok := p.(Reader); ok {
			out = append(out, r)
		}
	}
	if !registered {
		return nil, ErrMissing
	}
	if len(out) == 0 {
		return nil, ErrCapability
	}
	return out, nil
}

func main() {
	r, err := ResolveFirst([]string{"ao"}, map[string]any{"ao": Provider("AO")})
	fmt.Println(r.Read(), err)
}
