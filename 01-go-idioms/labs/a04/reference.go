package a04

import (
	"errors"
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
	if clock == nil {
		return nil, errors.New("clock required")
	}
	return &Registry{clock: clock, entries: make(map[string]Entry)}, nil
}
func (r *Registry) Register(id, name string) error {
	if id == "" || name == "" {
		return errors.New("id and name required")
	}
	if _, ok := r.entries[id]; ok {
		return errors.New("duplicate id")
	}
	r.entries[id] = Entry{Name: name, CreatedAt: r.clock()}
	return nil
}
func (r *Registry) Lookup(id string) (Entry, bool) { e, ok := r.entries[id]; return e, ok }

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

func (r *Registry) RegisterProvider(p NamedProvider) error {
	if p == nil {
		return errors.New("provider required")
	}
	return r.Register(p.ID(), p.Name())
}
