package a08

import (
	"errors"
	"net/url"
)

type Endpoint struct{ raw string }

func (e Endpoint) String() string { return e.raw }

func NewEndpoint(raw string) (Endpoint, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return Endpoint{}, errors.New("absolute HTTP endpoint without credentials required")
	}
	return Endpoint{raw: u.String()}, nil
}
