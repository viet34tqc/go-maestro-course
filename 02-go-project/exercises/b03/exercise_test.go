//go:build exercise

package main

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	cfg, err := Load(nil)
	if err != nil || cfg.Port != 8080 || cfg.Timeout != 2*time.Second {
		t.Fatalf("defaults %+v %v", cfg, err)
	}
	cfg, err = Load(map[string]string{"PORT": "9005", "TIMEOUT": "350ms"})
	if err != nil || cfg.Port != 9005 || cfg.Timeout != 350*time.Millisecond {
		t.Fatalf("override %+v %v", cfg, err)
	}
	for _, env := range []map[string]string{{"PORT": ""}, {"PORT": "0"}, {"PORT": "65536"}, {"PORT": "abc"}, {"TIMEOUT": "0s"}, {"TIMEOUT": "-1s"}, {"TIMEOUT": "soon"}} {
		if _, err := Load(env); err == nil {
			t.Fatalf("accepted %v", env)
		}
	}
}
