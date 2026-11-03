package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

type Device struct {
	ID string `json:"id"`
}
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("upstream status %d", e.Code) }

func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error) {
	if client == nil || client.Timeout <= 0 {
		return Device{}, errors.New("bounded client required")
	}
	if tenant == "" || token == "" {
		return Device{}, errors.New("tenant and token required")
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Device{}, errors.New("invalid base URL")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/device"
	u.RawPath = ""
	u.Fragment = ""
	q := u.Query()
	q.Set("tenant", tenant)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Device{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return Device{}, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Device{}, &StatusError{Code: resp.StatusCode}
	}
	const limit = 4096
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return Device{}, err
	}
	if len(raw) > limit {
		return Device{}, errors.New("response too large")
	}
	var device Device
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&device); err != nil {
		return Device{}, fmt.Errorf("decode: %w", err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Device{}, errors.New("trailing JSON")
	}
	if device.ID == "" {
		return Device{}, errors.New("missing device ID")
	}
	return device, nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"id":"d1"}`) }))
	defer srv.Close()
	d, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, srv.URL, "a/b", "secret")
	fmt.Println(d.ID, err)
}
