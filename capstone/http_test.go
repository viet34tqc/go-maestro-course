package capstone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHTTPFlowTwoAdaptersIdentityAndUnknownState(t *testing.T) {
	ao := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices/x" {
			t.Errorf("path=%q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"id":"x","name":"AO device","online":false}`))
	}))
	defer ao.Close()
	cc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"serial":"x","label":"CC device"}`))
	}))
	defer cc.Close()
	p1, err := NewHTTPProvider(ao.URL, ao.Client(), "ao")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := NewHTTPProvider(cc.URL, cc.Client(), "cc")
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(t.Context(), map[string]Tenant{"a": {ProviderID: "ao", Provider: p1}, "b": {ProviderID: "cc", Provider: p2}}, Config{TTL: time.Minute, FetchTimeout: time.Second, MaxEntries: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	identity := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer fixture-a":
			return "a", nil
		case "Bearer fixture-b":
			return "b", nil
		}
		return "", errors.New("unverified")
	}
	h := Handler(s, identity)
	for _, tc := range []struct {
		token, tenantHeader, name string
		status                    int
		unknown                   bool
	}{
		{"fixture-a", "b", "AO device", 200, false},
		{"fixture-b", "a", "CC device", 200, true},
		{"", "a", "", 401, false},
	} {
		r := httptest.NewRequest("GET", "/devices/x", nil)
		r.Header.Set("Authorization", "Bearer "+tc.token)
		r.Header.Set("X-Tenant-ID", tc.tenantHeader)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
		}
		if w.Code == 200 {
			var d Device
			if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
				t.Fatal(err)
			}
			if d.Name != tc.name || (d.Online == nil) != tc.unknown {
				t.Fatalf("%+v", d)
			}
			if d.Online != nil && *d.Online {
				t.Fatal("false lost")
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("HTTP cache scope")
			}
		}
	}
	s.BeginDrain()
	for path, want := range map[string]int{"/health/live": 204, "/health/ready": 503} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}

func TestHTTPRetryClassificationAndBodyLimits(t *testing.T) {
	for _, tc := range []struct {
		name, body    string
		status, calls int
		want          error
	}{
		{"retry_busy", `{"id":"x","name":"ok"}`, 503, 2, nil},
		{"not_found", `{}`, 404, 1, ErrNotFound},
		{"malformed", `{`, 200, 1, ErrInvalid},
		{"oversize", strings.Repeat("x", (64<<10)+1), 200, 1, ErrInvalid},
		{"trailing_json", `{"id":"x","name":"ok"}{}`, 200, 1, ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				status := tc.status
				if tc.name == "retry_busy" && n == 2 {
					status = 200
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer up.Close()
			p, err := NewHTTPProvider(up.URL, up.Client(), "ao")
			if err != nil {
				t.Fatal(err)
			}
			p.wait = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
			_, err = p.Fetch(t.Context(), "x")
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
			if int(calls.Load()) != tc.calls {
				t.Fatalf("calls %d", calls.Load())
			}
		})
	}
}

func TestHTTPProviderContextAndEscapedPath(t *testing.T) {
	started, finished := make(chan struct{}), make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done(); close(finished) }))
	defer up.Close()
	p, err := NewHTTPProvider(up.URL, up.Client(), "ao")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := p.Fetch(ctx, "x"); done <- err }()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	<-finished
	pathServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || r.URL.EscapedPath() != "/devices/a%2Fb%3Fc" {
			t.Errorf("bad escaped URL %s", r.URL.String())
		}
		_, _ = w.Write([]byte(`{"id":"a/b?c","name":"ok"}`))
	}))
	defer pathServer.Close()
	p, err = NewHTTPProvider(pathServer.URL, pathServer.Client(), "ao")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Fetch(t.Context(), "a/b?c"); err != nil {
		t.Fatal(err)
	}
}

func TestServiceCancellationIs503AndErrorsAreNotCacheable(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	p := fetchFunc(func(ctx context.Context, _ string) (Device, error) {
		close(started)
		<-ctx.Done()
		return Device{}, ctx.Err()
	})
	s, err := NewService(parent, map[string]Tenant{"a": {ProviderID: "one", Provider: p}}, Config{TTL: time.Minute, FetchTimeout: time.Hour, MaxEntries: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h := Handler(s, func(*http.Request) (string, error) { return "a", nil })
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(w, httptest.NewRequest("GET", "/devices/x", nil)); close(done) }()
	<-started
	cancel() // The application cancels work; the HTTP caller remains connected.
	<-done
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("shared cancellation status=%d body=%q", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("error response may be cached")
	}
	for _, tc := range []struct {
		path     string
		identity IdentityResolver
		want     int
	}{
		{"/devices/x", nil, http.StatusUnauthorized},
		{"/unknown", nil, http.StatusNotFound},
	} {
		r := httptest.NewRecorder()
		Handler(s, tc.identity).ServeHTTP(r, httptest.NewRequest("GET", tc.path, nil))
		if r.Code != tc.want || r.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: code=%d cache=%q", tc.path, r.Code, r.Header().Get("Cache-Control"))
		}
	}
}

func TestProviderBaseURLTrailingSlashAndPrefix(t *testing.T) {
	for _, tc := range []struct{ suffix, want string }{
		{"", "/devices/x"},
		{"/", "/devices/x"},
		{"/api", "/api/devices/x"},
		{"/api/", "/api/devices/x"},
		{"/api%2Fv1/", "/api%2Fv1/devices/x"},
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.EscapedPath(); got != tc.want {
					t.Errorf("path=%q want=%q", got, tc.want)
				}
				_, _ = w.Write([]byte(`{"id":"x","name":"ok"}`))
			}))
			defer up.Close()
			p, err := NewHTTPProvider(up.URL+tc.suffix, up.Client(), "ao")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p.Fetch(t.Context(), "x"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
