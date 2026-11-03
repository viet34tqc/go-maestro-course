// Package a10 contains an intentionally unfinished student exercise.
package a10

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func NewRequest(tenant, path string) (Request, error) {
	panic("exercise not implemented")
}
