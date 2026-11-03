package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Config struct {
	Environment string
	BaseURL     string
	Timeout     time.Duration
}
type Snapshot struct{ current atomic.Pointer[Config] }

func (s *Snapshot) Store(c Config) { copy := c; s.current.Store(&copy) }
func (s *Snapshot) Load() (Config, bool) {
	p := s.current.Load()
	if p == nil {
		return Config{}, false
	}
	return *p, true
}

func ParseConfig(data []byte, env map[string]string) (Config, error) {
	// JSON is a YAML 1.2 subset; this stdlib model does not parse general YAML.
	raw := struct {
		Environment string `json:"environment"`
		BaseURL     string `json:"base_url"`
		Timeout     string `json:"timeout"`
	}{"dev", "http://localhost:8080", "2s"}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Config{}, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Config{}, errors.New("one document required")
	}
	for key, value := range env {
		switch key {
		case "APP_ENV":
			raw.Environment = value
		case "APP_BASE_URL":
			raw.BaseURL = value
		case "APP_TIMEOUT":
			raw.Timeout = value
		}
	}
	if raw.Environment != "dev" && raw.Environment != "test" && raw.Environment != "prod" {
		return Config{}, errors.New("invalid environment")
	}
	u, err := url.Parse(raw.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Config{}, errors.New("invalid URL")
	}
	if raw.Environment == "prod" && u.Scheme != "https" {
		return Config{}, errors.New("production requires HTTPS")
	}
	timeout, err := time.ParseDuration(raw.Timeout)
	if err != nil || timeout <= 0 {
		return Config{}, errors.New("timeout must be positive")
	}
	return Config{raw.Environment, raw.BaseURL, timeout}, nil
}

func main() {
	cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "test"})
	var snapshots Snapshot
	if err == nil {
		snapshots.Store(cfg)
	}
	current, _ := snapshots.Load()
	fmt.Println(current.Environment, current.Timeout, err)
}
