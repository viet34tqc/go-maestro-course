package capstone

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fetchFunc func(context.Context, string) (Device, error)

func (f fetchFunc) Fetch(ctx context.Context, id string) (Device, error) { return f(ctx, id) }

func newTestService(t *testing.T, p Provider, cfg Config) *Service {
	t.Helper()
	if cfg.TTL == 0 {
		cfg.TTL = time.Minute
	}
	if cfg.FetchTimeout == 0 {
		cfg.FetchTimeout = time.Second
	}
	if cfg.MaxEntries == 0 {
		cfg.MaxEntries = 2
	}
	s, err := NewService(context.Background(), map[string]Tenant{"a": {ProviderID: "one", Provider: p}, "b": {ProviderID: "two", Provider: p}}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestTenantScopedCacheTTLAndDefensiveCopy(t *testing.T) {
	var calls atomic.Int32
	var ticks atomic.Int64
	now := func() time.Time { return time.Unix(ticks.Load(), 0) }
	p := fetchFunc(func(_ context.Context, id string) (Device, error) {
		calls.Add(1)
		v := false
		return Device{ID: id, Name: "device", Online: &v}, nil
	})
	s := newTestService(t, p, Config{TTL: time.Second, Now: now})
	first, err := s.Get(t.Context(), "a", "x")
	if err != nil {
		t.Fatal(err)
	}
	*first.Online = true
	again, err := s.Get(t.Context(), "a", "x")
	if err != nil || *again.Online {
		t.Fatalf("cached alias: %+v %v", again, err)
	}
	if _, err = s.Get(t.Context(), "b", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("cross-tenant cache: %d", calls.Load())
	}
	ticks.Store(1) // At expiry, the entry is stale (not just after expiry).
	if _, err = s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expired entry reused: %d", calls.Load())
	}
	if _, err = s.Get(t.Context(), "missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

// observedContext closes waiting only after Get reaches its wait select.
// This is an explicit synchronization barrier, not a scheduling delay.
type observedContext struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

func (c *observedContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestCoalescingAndIndependentCallerCancellation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	p := fetchFunc(func(ctx context.Context, id string) (Device, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			return Device{ID: id, Name: "shared"}, nil
		case <-ctx.Done():
			return Device{}, ctx.Err()
		}
	})
	s := newTestService(t, p, Config{})
	caller, cancel := context.WithCancel(t.Context())
	defer cancel()
	first := make(chan error, 1)
	go func() { _, err := s.Get(caller, "a", "x"); first <- err }()
	<-started
	secondCtx := &observedContext{Context: t.Context(), waiting: make(chan struct{})}
	second := make(chan error, 1)
	go func() {
		d, err := s.Get(secondCtx, "a", "x")
		if err == nil && d.Name != "shared" {
			err = ErrInvalid
		}
		second <- err
	}()
	<-secondCtx.waiting
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	releaseOnce.Do(func() { close(release) })
	if err := <-second; err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("got %d fetches", calls.Load())
	}
}

func TestFailedOrMalformedWorkIsNotCached(t *testing.T) {
	var calls atomic.Int32
	p := fetchFunc(func(_ context.Context, id string) (Device, error) {
		switch calls.Add(1) {
		case 1:
			return Device{}, ErrUnavailable
		case 2:
			return Device{ID: "wrong", Name: "bad"}, nil
		default:
			return Device{ID: id, Name: "good"}, nil
		}
	})
	s := newTestService(t, p, Config{})
	if _, err := s.Get(t.Context(), "a", "x"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls=%d", calls.Load())
	}
}

func TestCacheCapacityAndClosedService(t *testing.T) {
	p := fetchFunc(func(_ context.Context, id string) (Device, error) { return Device{ID: id, Name: "ok"}, nil })
	s := newTestService(t, p, Config{MaxEntries: 2})
	for _, id := range []string{"a", "b", "c", "d"} {
		if _, err := s.Get(t.Context(), "a", id); err != nil {
			t.Fatal(err)
		}
	}
	s.mu.Lock()
	n := len(s.cache)
	s.mu.Unlock()
	if n > 2 {
		t.Fatalf("unbounded cache: %d", n)
	}
	s.BeginDrain()
	if _, err := s.Get(t.Context(), "a", "d"); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	s.Close()
	s.Close() // Safe repeated cleanup, including testing's Cleanup.
}

func TestSharedDeadlineAndShutdownJoin(t *testing.T) {
	started, finished := make(chan struct{}), make(chan struct{})
	p := fetchFunc(func(ctx context.Context, _ string) (Device, error) {
		close(started)
		<-ctx.Done()
		close(finished)
		return Device{}, ctx.Err()
	})
	s := newTestService(t, p, Config{FetchTimeout: 20 * time.Millisecond})
	_, err := s.Get(t.Context(), "a", "x")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	<-started
	<-finished
	s.Close()
	// A distinct service proves Close cancels work before its large work deadline.
	start2, finish2 := make(chan struct{}), make(chan struct{})
	p2 := fetchFunc(func(ctx context.Context, _ string) (Device, error) {
		close(start2)
		<-ctx.Done()
		close(finish2)
		return Device{}, ctx.Err()
	})
	s2 := newTestService(t, p2, Config{FetchTimeout: time.Hour})
	done := make(chan error, 1)
	go func() { _, err := s2.Get(t.Context(), "a", "x"); done <- err }()
	<-start2
	s2.Close()
	<-finish2
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConstructorAndCanceledCaller(t *testing.T) {
	if _, err := NewService(context.Background(), nil, Config{}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	var calls atomic.Int32
	s := newTestService(t, fetchFunc(func(context.Context, string) (Device, error) { calls.Add(1); return Device{}, nil }), Config{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Get(ctx, "a", "x"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("canceled caller started work")
	}
}
