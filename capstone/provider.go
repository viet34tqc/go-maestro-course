package capstone

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPProvider is a shared transport with two explicitly different wire schemas.
type HTTPProvider struct {
	base     *url.URL
	client   *http.Client
	schema   string
	attempts int
	wait     func(context.Context, time.Duration) error
}

func NewHTTPProvider(base string, client *http.Client, schema string) (*HTTPProvider, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || client == nil || (schema != "ao" && schema != "cc") {
		return nil, fmt.Errorf("provider config: %w", ErrInvalid)
	}
	return &HTTPProvider{base: u, client: client, schema: schema, attempts: 2, wait: waitContext}, nil
}

func waitContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (p *HTTPProvider) Fetch(ctx context.Context, id string) (Device, error) {
	for attempt := 0; attempt < p.attempts; attempt++ {
		d, retry, err := p.once(ctx, id)
		if !retry || attempt+1 == p.attempts {
			return d, err
		}
		if err := p.wait(ctx, time.Duration(attempt+1)*10*time.Millisecond); err != nil {
			return Device{}, err
		}
	}
	return Device{}, ErrUnavailable
}

func (p *HTTPProvider) once(ctx context.Context, id string) (Device, bool, error) {
	u := *p.base
	u.Path = strings.TrimRight(p.base.Path, "/") + "/devices/" + id
	u.RawPath = strings.TrimRight(p.base.EscapedPath(), "/") + "/devices/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Device{}, false, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return Device{}, false, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotFound:
		return Device{}, false, ErrNotFound
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return Device{}, true, ErrUnavailable
	case http.StatusOK:
	default:
		return Device{}, false, fmt.Errorf("status %d: %w", resp.StatusCode, ErrUnavailable)
	}
	const maxBody = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return Device{}, false, fmt.Errorf("read: %w", err)
	}
	if len(raw) > maxBody {
		return Device{}, false, fmt.Errorf("body too large: %w", ErrInvalid)
	}
	d, err := p.decode(raw)
	return d, false, err
}

func (p *HTTPProvider) decode(raw []byte) (Device, error) {
	var d Device
	if p.schema == "ao" {
		var wire struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Online *bool  `json:"online"`
		}
		if err := json.Unmarshal(raw, &wire); err != nil {
			return Device{}, fmt.Errorf("ao decode: %w", ErrInvalid)
		}
		d = Device{wire.ID, wire.Name, wire.Online}
	} else {
		var wire struct {
			Serial string  `json:"serial"`
			Label  string  `json:"label"`
			State  *string `json:"state"`
		}
		if err := json.Unmarshal(raw, &wire); err != nil {
			return Device{}, fmt.Errorf("cc decode: %w", ErrInvalid)
		}
		d = Device{ID: wire.Serial, Name: wire.Label}
		if wire.State != nil {
			switch *wire.State {
			case "up":
				v := true
				d.Online = &v
			case "down":
				v := false
				d.Online = &v
			default:
				return Device{}, fmt.Errorf("cc state: %w", ErrInvalid)
			}
		}
	}
	if d.ID == "" || d.Name == "" {
		return Device{}, errors.Join(ErrInvalid, errors.New("required wire field missing"))
	}
	return d, nil
}
