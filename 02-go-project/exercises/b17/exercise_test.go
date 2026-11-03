//go:build exercise

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	h := NewHandler()
	for _, tc := range []struct {
		method, path, body, ct string
		code                   int
	}{
		{"POST", "/tenants/a/echo", `{"name":"Go"}`, "application/json", 201},
		{"POST", "/tenants/a/echo", `{"name":""}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"Go","oops":1}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"Go"} {}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"` + strings.Repeat("x", 1100) + `"}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{}`, "text/plain", 415},
		{"GET", "/tenants/a/echo", "", "", 405},
		{"GET", "/missing", "", "", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.ct)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || w.Header().Get("X-Course") != "b17" {
			t.Fatalf("%+v got %d", tc, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/events", nil))
	if !w.Flushed || strings.Count(w.Body.String(), "\n") != 2 {
		t.Fatal(w.Body.String())
	}
}
