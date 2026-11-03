//go:build exercise

package main

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestBuild(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("nil dependency accepted")
	}
	calls := 0
	h, err := Build(func(id string) (string, error) {
		calls++
		if id == "bad" {
			return "", errors.New("private token")
		}
		return "device:" + id, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, body string
		status   int
	}{{"x", "device:x", 200}, {"bad", "lookup failed\n", 502}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/?id="+tc.id, nil))
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Fatalf("got %d %q", w.Code, w.Body.String())
		}
	}
	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}
