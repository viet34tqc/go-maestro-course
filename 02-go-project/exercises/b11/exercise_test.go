//go:build exercise

package main

import (
	"net/http/httptest"
	"testing"
)

func TestProbe(t *testing.T) {
	h := &Health{}
	if Probe(h, "live") != 200 || Probe(h, "ready") != 503 || Probe(h, "startup") != 503 {
		t.Fatal("initial semantics")
	}
	h.Started.Store(true)
	h.Ready.Store(true)
	if Probe(h, "ready") != 200 {
		t.Fatal("ready")
	}
	h.Draining.Store(true)
	if Probe(h, "ready") != 503 || Probe(h, "live") != 200 {
		t.Fatal("draining must not imply dead")
	}
	h.Draining.Store(false)
	h.Ready.Store(false)
	if Probe(h, "ready") != 503 || Probe(h, "startup") != 200 {
		t.Fatal("dependency outage must not undo startup")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/?kind=ready", nil))
	if w.Code != 503 || w.Body.String() != "Service Unavailable\n" {
		t.Fatalf("response %d %q", w.Code, w.Body.String())
	}
	if Probe(h, "unknown") != 404 || Probe(nil, "ready") != 503 {
		t.Fatal("invalid probe handling")
	}
}
