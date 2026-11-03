// Package capstone composes the course's read-path mechanisms into a small service.
package capstone

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrNotFound    = errors.New("device not found")
	ErrUnavailable = errors.New("provider unavailable")
	ErrInvalid     = errors.New("invalid data")
	ErrClosed      = errors.New("service closed")
)

type Device struct {
	ID     string `json:"id"`
	Name   string `json:"displayName"`
	Online *bool  `json:"online"`
}

// clone preserves unknown (nil) and prevents callers mutating cached state.
func clone(d Device) Device {
	if d.Online != nil {
		v := *d.Online
		d.Online = &v
	}
	return d
}

type Provider interface {
	Fetch(context.Context, string) (Device, error)
}

type Tenant struct {
	ProviderID string
	Provider   Provider
}

type Config struct {
	TTL          time.Duration
	FetchTimeout time.Duration
	MaxEntries   int
	Now          func() time.Time
}

type key struct{ tenant, provider, device string }
type cached struct {
	device  Device
	expires time.Time
}
type flight struct {
	done   chan struct{}
	device Device
	err    error
}

type Service struct {
	mu      sync.Mutex
	tenants map[string]Tenant
	cache   map[key]cached
	flights map[key]*flight
	cfg     Config
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	closed  bool
}

func NewService(parent context.Context, tenants map[string]Tenant, cfg Config) (*Service, error) {
	if parent == nil || len(tenants) == 0 || cfg.TTL <= 0 || cfg.FetchTimeout <= 0 || cfg.MaxEntries < 1 {
		return nil, fmt.Errorf("config: %w", ErrInvalid)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	copyTenants := make(map[string]Tenant, len(tenants))
	for id, t := range tenants {
		if id == "" || t.ProviderID == "" || t.Provider == nil {
			return nil, fmt.Errorf("tenant: %w", ErrInvalid)
		}
		copyTenants[id] = t
	}
	ctx, cancel := context.WithCancel(parent)
	return &Service{tenants: copyTenants, cache: make(map[key]cached), flights: make(map[key]*flight), cfg: cfg, ctx: ctx, cancel: cancel}, nil
}

// Get uses caller context only for waiting. Shared work belongs to the service.
func (s *Service) Get(ctx context.Context, tenantID, id string) (Device, error) {
	if err := ctx.Err(); err != nil {
		return Device{}, err
	}
	if id == "" {
		return Device{}, ErrInvalid
	}
	s.mu.Lock()
	if s.closed || s.ctx.Err() != nil {
		s.mu.Unlock()
		return Device{}, ErrClosed
	}
	t, ok := s.tenants[tenantID]
	if !ok {
		s.mu.Unlock()
		return Device{}, ErrNotFound
	}
	k := key{tenantID, t.ProviderID, id}
	if c, ok := s.cache[k]; ok {
		if s.cfg.Now().Before(c.expires) {
			s.mu.Unlock()
			return clone(c.device), nil
		}
		delete(s.cache, k)
	}
	f, ok := s.flights[k]
	if !ok {
		f = &flight{done: make(chan struct{})}
		s.flights[k] = f
		s.wg.Add(1) // Protected by mu together with closed: Add cannot race Close/Wait.
		go s.load(k, t.Provider, f)
	}
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return Device{}, ctx.Err()
	case <-f.done:
		if err := ctx.Err(); err != nil {
			return Device{}, err
		}
		return clone(f.device), f.err
	}
}

func (s *Service) load(k key, p Provider, f *flight) {
	defer s.wg.Done()
	ctx, cancel := context.WithTimeout(s.ctx, s.cfg.FetchTimeout)
	defer cancel()
	d, err := p.Fetch(ctx, k.device)
	// Even a poorly behaved dependency must not publish a late result as success.
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil && (d.ID != k.device || d.Name == "") {
		err = ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil && !s.closed {
		// Bounded cache: expire first, then arbitrary eviction. This is not LRU.
		now := s.cfg.Now()
		for old, c := range s.cache {
			if !now.Before(c.expires) {
				delete(s.cache, old)
			}
		}
		if len(s.cache) >= s.cfg.MaxEntries {
			for old := range s.cache {
				delete(s.cache, old)
				break
			}
		}
		s.cache[k] = cached{clone(d), now.Add(s.cfg.TTL)}
	}
	f.device, f.err = clone(d), err
	delete(s.flights, k)
	close(f.done) // Publishes device and err to all waiters.
}

// Close rejects new work, cancels in-flight requests and joins owned goroutines.
// Providers must cooperate with context; Go cannot forcibly stop a goroutine.
func (s *Service) BeginDrain() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
}

func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	s.cancel()
	s.mu.Unlock()
	s.wg.Wait()
}
