// Package a04 contains an intentionally unfinished student exercise.
package a04

import (
	"time"
)

type Entry struct {
	Name      string
	CreatedAt time.Time
}
type Registry struct {
	clock   func() time.Time
	entries map[string]Entry
}

func NewRegistry(clock func() time.Time) (*Registry, error) {
	panic("exercise not implemented")
}
func (r *Registry) Register(id, name string) error {
	panic("exercise not implemented")
}
func (r *Registry) Lookup(id string) (Entry, bool) {
	panic("exercise not implemented")
}

// NamedProvider exposes stable registry identity without exposing provider storage.
type NamedProvider interface {
	ID() string
	Name() string
}
type provider struct {
	id   string
	name string
}

func (p *provider) ID() string   { return p.id }
func (p *provider) Name() string { return p.name }

var _ NamedProvider = (*provider)(nil)

func NewProvider(id, name string) NamedProvider { return &provider{id: id, name: name} }

func (r *Registry) RegisterProvider(p NamedProvider) error { panic("exercise not implemented") }
