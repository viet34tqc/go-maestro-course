//go:build exercise

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	body := `{"id":"d1"}`
	code := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/device" || r.URL.Query().Get("tenant") != "a/b &x" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("request", r.URL)
		}
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()
	client := &http.Client{Timeout: time.Second}
	d, err := Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
	if d.ID != "d1" || err != nil {
		t.Fatal(d, err)
	}
	for _, raw := range []string{`{}`, `{"id":"x"} {}`, strings.Repeat("x", 4097), `{"id":"x","extra":1}`} {
		body = raw
		_, err = Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
		if err == nil {
			t.Fatal(raw)
		}
	}
	code = 503
	_, err = Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
	var status *StatusError
	if !errors.As(err, &status) || status.Code != 503 {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Fetch(ctx, client, srv.URL, "a/b &x", "secret")
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = Fetch(context.Background(), client, "ftp://host", "a", "b"); err == nil {
		t.Fatal("scheme")
	}
	if _, err = Fetch(context.Background(), &http.Client{}, srv.URL, "a", "b"); err == nil {
		t.Fatal("timeout")
	}
}
