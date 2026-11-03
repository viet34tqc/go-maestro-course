//go:build exercise

package main

import (
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{}`), nil)
	if err != nil || cfg.Timeout != 2*time.Second || cfg.Environment != "dev" {
		t.Fatal(cfg, err)
	}
	cfg, err = ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "prod", "APP_BASE_URL": "https://example.test", "APP_TIMEOUT": "5s"})
	if err != nil || cfg.Timeout != 5*time.Second || cfg.Environment != "prod" {
		t.Fatal(cfg, err)
	}
	for _, raw := range []string{`{"timeout":"0s"}`, `{"timeout":"-1s"}`, `{"environment":"oops"}`, `{"environment":"prod"}`, `{"unknown":1}`, `{} {}`, `{"base_url":"ftp://host"}`} {
		if _, err := ParseConfig([]byte(raw), nil); err == nil {
			t.Fatal(raw)
		}
	}
	var store Snapshot
	if _, ok := store.Load(); ok {
		t.Fatal("uninitialized")
	}
	store.Store(cfg)
	copy, _ := store.Load()
	copy.BaseURL = "changed"
	same, _ := store.Load()
	if same.BaseURL != cfg.BaseURL {
		t.Fatal("alias")
	}
	// Invalid candidate never replaces the last valid snapshot.
	before, _ := store.Load()
	candidate, err := ParseConfig([]byte(`{"timeout":"bad"}`), nil)
	if err == nil {
		store.Store(candidate)
	}
	after, _ := store.Load()
	if before != after {
		t.Fatal("lost config")
	}
}
