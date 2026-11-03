package a10

import "errors"

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func NewRequest(tenant, path string) (Request, error) {
	if tenant == "" || path == "" || path[0] != '/' {
		return Request{}, errors.New("tenant and absolute path required")
	}
	return Request{Metadata: Metadata{Tenant: tenant}, Path: path}, nil
}
