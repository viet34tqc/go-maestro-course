# Chặng 1 — HTTP foundation hoàn chỉnh của buổi 001–016

[Mục lục](README.md) · [Cách liên hệ với Maestro thật](LIEN-HE-MAESTRO.md) · [Kiểm tra](KIEM-TRA.md)

Bản này ghép các kỹ thuật đã học thành một Go service có HTTP API, tenant-aware routing, hai provider adapters, cache và shared fetch. Hai upstream servers cũng viết bằng Go để bạn tự chạy toàn bộ mà không cần tài khoản provider hoặc database. Các tên AO và CloudCheck mô tả hai kiểu schema giả lập, không gọi hệ thống thật.

Bản snapshot này kết thúc chặng HTTP foundation, chưa phải toàn bộ lộ trình 40 sessions. Từ buổi 017, dùng [transport milestone](MILESTONE-TRANSPORT.md), rồi [identity/data milestone](sessions/032/MILESTONE-IDENTITY-DATA.md) để học các tầng tiếp theo. Code bên dưới vẫn là source của chặng 1.

## Kiến trúc của bản học

```mermaid
flowchart LR
    C[HTTP client] --> H[Handler + IdentityResolver]
    H --> S[Service: tenant routing]
    S --> K[Scoped cache + shared fetch]
    K --> A[AO HTTP adapter]
    K --> B[CloudCheck HTTP adapter]
    A --> U[AO fixture bằng Go]
    B --> V[CloudCheck fixture bằng Go]
```

Đây là phần backend xử lý request và thích nghi với providers, tương ứng một lát cắt của core/BFF trong Maestro. Maestro thật còn dùng Envoy làm data plane và Go control plane phân phối cấu hình xDS; server net/http ở đây không phải implementation thay thế Envoy. Buổi 15 giải thích cách nối lớp transport và contract khi tiến tới architecture ấy.

## Tự dựng bản chạy được

Bộ tài liệu chỉ giao Markdown. Nếu muốn chạy, tạo một thư mục thực hành trống, rồi lưu từng khối dưới đây theo tên file ở tiêu đề. Giữ đúng cây thư mục và không chép dấu code fence. Không đặt các lab độc lập của sessions vào cùng package với ứng dụng này vì chúng có thể khai báo trùng tên.

Cần Go 1.25 trở lên. Module chỉ dùng standard library. Từ thư mục có go.mod, bạn có thể chạy `go test -race -count=1 ./...` để kiểm tra trước khi mở servers.

Mở terminal thứ nhất để chạy hai upstream fixtures:

```sh
go run ./cmd/fixtures
```

Mở terminal thứ hai, vẫn tại cùng thư mục, để chạy gateway:

```sh
AO_URL=http://127.0.0.1:18081 CC_URL=http://127.0.0.1:18082 GATEWAY_PORT=18080 go run ./cmd/gateway
```

Các giá trị này là địa chỉ localhost cho bài học. Nếu port bận, chọn port khác bằng AO_LISTEN/CC_LISTEN ở fixtures và cập nhật AO_URL/CC_URL ở gateway. Không cần dùng file .env của repository đang làm việc.

Mở terminal thứ ba để gọi API:

```sh
curl -i -H 'Authorization: Bearer demo-a' http://127.0.0.1:18080/devices/x
curl -i -H 'Authorization: Bearer demo-b' http://127.0.0.1:18080/devices/x
curl -i -H 'X-Tenant-ID: tenant-a' http://127.0.0.1:18080/devices/x
```

Call đầu trả device có displayName là AO fixture và online=false. Call thứ hai trả CloudCheck fixture và online=null, nghĩa là trạng thái chưa biết. Call cuối chỉ tự khai tenant nên bị từ chối với HTTP 401. demo-a và demo-b là public fixtures của bài học; chúng giúp test identity boundary, không phải OIDC tokens hoặc cơ chế xác thực dùng thật.

Dùng Ctrl+C ở từng terminal server để dừng. Gateway ngừng nhận công việc mới, chờ HTTP requests đang chạy rồi hủy và đợi các shared work mà nó sở hữu. Go không thể ép một provider bỏ qua context tự dừng, nên adapter phải truyền context xuống HTTP request.

## Code đầy đủ

### `cmd/fixtures/main.go`

```go
// Two educational upstream providers. No real account or credentials are used.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func handler(schema string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "missing" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if schema == "ao" {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "name": "AO fixture", "online": false})
			return
		}
		// Missing state is intentionally unknown, not equivalent to down.
		_ = json.NewEncoder(w).Encode(map[string]any{"serial": id, "label": "CloudCheck fixture"})
	})
	return mux
}

func run() error {
	addresses := []string{os.Getenv("AO_LISTEN"), os.Getenv("CC_LISTEN")}
	if addresses[0] == "" {
		addresses[0] = "127.0.0.1:18081"
	}
	if addresses[1] == "" {
		addresses[1] = "127.0.0.1:18082"
	}
	schemas := []string{"ao", "cc"}
	servers := make([]*http.Server, 0, 2)
	listeners := make([]net.Listener, 0, 2)
	defer func() {
		for _, l := range listeners {
			_ = l.Close()
		}
	}()
	for i, addr := range addresses {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		listeners = append(listeners, l)
		servers = append(servers, &http.Server{Handler: handler(schemas[i]), ReadHeaderTimeout: 2 * time.Second, IdleTimeout: 30 * time.Second})
		slog.Info("fixture ready", "provider", schemas[i], "addr", l.Addr())
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, len(servers))
	for i, s := range servers {
		go func() { done <- s.Serve(listeners[i]) }()
	}
	var failure error
	consumed := 0
	select {
	case <-ctx.Done():
	case err := <-done:
		consumed++
		if !errors.Is(err, http.ErrServerClosed) {
			failure = err
		}
	}
	for _, s := range servers {
		shutdown, cancel := context.WithTimeout(context.Background(), time.Second)
		if err := s.Shutdown(shutdown); err != nil {
			_ = s.Close()
			if failure == nil {
				failure = err
			}
		}
		cancel()
	}
	for consumed < len(servers) {
		err := <-done
		consumed++
		if err != nil && !errors.Is(err, http.ErrServerClosed) && failure == nil {
			failure = err
		}
	}
	return failure
}
func main() {
	if err := run(); err != nil {
		slog.Error("fixtures stopped", "error", err)
		os.Exit(1)
	}
}
```

### `cmd/fixtures/main_test.go`

```go
package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestFixturesHaveDifferentWireSchemas(t *testing.T) {
	for _, schema := range []string{"ao", "cc"} {
		w := httptest.NewRecorder()
		handler(schema).ServeHTTP(w, httptest.NewRequest("GET", "/devices/x", nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		var data map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		if schema == "ao" {
			if data["id"] != "x" || data["online"] != false {
				t.Fatal(data)
			}
		} else {
			if data["serial"] != "x" {
				t.Fatal(data)
			}
			if _, ok := data["state"]; ok {
				t.Fatal("unknown state must remain absent")
			}
		}
		missing := httptest.NewRecorder()
		handler(schema).ServeHTTP(missing, httptest.NewRequest("GET", "/devices/missing", nil))
		if missing.Code != 404 {
			t.Fatal(missing.Code)
		}
	}
}
```

### `cmd/gateway/main.go`

```go
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	gateway "example.com/learn/maestro-gateway"
)

func run() error {
	ao, cc := os.Getenv("AO_URL"), os.Getenv("CC_URL")
	if ao == "" || cc == "" {
		return errors.New("set AO_URL and CC_URL to your local upstream fixtures; see the course snapshot")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = time.Second
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	p1, err := gateway.NewHTTPProvider(ao, client, "ao")
	if err != nil {
		return err
	}
	p2, err := gateway.NewHTTPProvider(cc, client, "cc")
	if err != nil {
		return err
	}
	svc, err := gateway.NewService(context.Background(), map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: p1}, "tenant-b": {ProviderID: "cc-account-b", Provider: p2}}, gateway.Config{TTL: time.Second, FetchTimeout: 2 * time.Second, MaxEntries: 256})
	if err != nil {
		return err
	}
	defer svc.Close()
	// Development fixture only: these strings are public sample data, NOT real credentials.
	identity := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer demo-a":
			return "tenant-a", nil
		case "Bearer demo-b":
			return "tenant-b", nil
		}
		return "", errors.New("unknown development fixture")
	}
	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("GATEWAY_PORT must be 1..65535")
	}
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: gateway.Handler(svc, identity), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	slog.Info("learning Maestro gateway listening", "addr", srv.Addr)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		svc.BeginDrain()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdown)
		if err != nil {
			_ = srv.Close()
		}
		<-done
		return err
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}
```

### `domain.go`

```go
package gateway

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("device not found")
	ErrUnavailable = errors.New("provider unavailable")
	ErrInvalid     = errors.New("invalid data")
	ErrClosed      = errors.New("service closed")
)

type Device struct {
	ID     string `json:"id"`
	Name   string `json:"displayName"`
	Online *bool  `json:"online"`
}

// clone preserves unknown (nil) and prevents callers mutating cached state.
func clone(d Device) Device {
	if d.Online != nil {
		v := *d.Online
		d.Online = &v
	}
	return d
}

type Provider interface {
	Fetch(context.Context, string) (Device, error)
}

type Tenant struct {
	ProviderID string
	Provider   Provider
}

type Config struct {
	TTL          time.Duration
	FetchTimeout time.Duration
	MaxEntries   int
	Now          func() time.Time
}
```

### `go.mod`

```text
module example.com/learn/maestro-gateway

go 1.25.0
```

### `http.go`

```go
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// IdentityResolver represents a trusted authentication boundary. An unverified
// tenant header must never be used as its production implementation.
type IdentityResolver func(*http.Request) (string, error)

func Handler(s *Service, identity IdentityResolver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		ready := !s.closed && s.ctx.Err() == nil
		s.mu.Unlock()
		if !ready {
			http.Error(w, "draining", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		if identity == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tenant, err := identity(r)
		if err != nil || tenant == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id := r.PathValue("id")
		if len(id) > 128 || strings.TrimSpace(id) == "" {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		d, err := s.Get(r.Context(), tenant, id)
		if err != nil {
			status := http.StatusBadGateway
			switch {
			case errors.Is(err, ErrNotFound):
				status = http.StatusNotFound
			case errors.Is(err, ErrClosed):
				status = http.StatusServiceUnavailable
			case errors.Is(err, context.DeadlineExceeded):
				status = http.StatusGatewayTimeout
			case errors.Is(err, context.Canceled):
				if r.Context().Err() != nil {
					return
				}
				status = http.StatusServiceUnavailable
			}
			http.Error(w, http.StatusText(status), status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store") // Shared HTTP caches lack our tenant scope.
		_ = json.NewEncoder(w).Encode(d)            // A socket write error cannot be repaired by a second response.
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Include private errors too; a cookie-authenticated 404 must not be
		// cached by an intermediary that does not understand tenant identity.
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}
```

### `http_test.go`

```go
package gateway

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
```

### `provider.go`

```go
package gateway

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
```

### `service.go`

```go
package gateway

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type key struct{ tenant, provider, device string }
type cached struct {
	device  Device
	expires time.Time
}
type flight struct {
	done   chan struct{}
	device Device
	err    error
}

type Service struct {
	mu      sync.Mutex
	tenants map[string]Tenant
	cache   map[key]cached
	flights map[key]*flight
	cfg     Config
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	closed  bool
}

func NewService(parent context.Context, tenants map[string]Tenant, cfg Config) (*Service, error) {
	if parent == nil || len(tenants) == 0 || cfg.TTL <= 0 || cfg.FetchTimeout <= 0 || cfg.MaxEntries < 1 {
		return nil, fmt.Errorf("config: %w", ErrInvalid)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	copyTenants := make(map[string]Tenant, len(tenants))
	for id, t := range tenants {
		if id == "" || t.ProviderID == "" || t.Provider == nil {
			return nil, fmt.Errorf("tenant: %w", ErrInvalid)
		}
		copyTenants[id] = t
	}
	ctx, cancel := context.WithCancel(parent)
	return &Service{tenants: copyTenants, cache: make(map[key]cached), flights: make(map[key]*flight), cfg: cfg, ctx: ctx, cancel: cancel}, nil
}

// Get uses caller context only for waiting. Shared work belongs to the service.
func (s *Service) Get(ctx context.Context, tenantID, id string) (Device, error) {
	if err := ctx.Err(); err != nil {
		return Device{}, err
	}
	if id == "" {
		return Device{}, ErrInvalid
	}
	s.mu.Lock()
	if s.closed || s.ctx.Err() != nil {
		s.mu.Unlock()
		return Device{}, ErrClosed
	}
	t, ok := s.tenants[tenantID]
	if !ok {
		s.mu.Unlock()
		return Device{}, ErrNotFound
	}
	k := key{tenantID, t.ProviderID, id}
	if c, ok := s.cache[k]; ok {
		if s.cfg.Now().Before(c.expires) {
			s.mu.Unlock()
			return clone(c.device), nil
		}
		delete(s.cache, k)
	}
	f, ok := s.flights[k]
	if !ok {
		f = &flight{done: make(chan struct{})}
		s.flights[k] = f
		s.wg.Add(1) // Protected by mu together with closed: Add cannot race Close/Wait.
		go s.load(k, t.Provider, f)
	}
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return Device{}, ctx.Err()
	case <-f.done:
		if err := ctx.Err(); err != nil {
			return Device{}, err
		}
		return clone(f.device), f.err
	}
}

func (s *Service) load(k key, p Provider, f *flight) {
	defer s.wg.Done()
	ctx, cancel := context.WithTimeout(s.ctx, s.cfg.FetchTimeout)
	defer cancel()
	d, err := p.Fetch(ctx, k.device)
	// Even a poorly behaved dependency must not publish a late result as success.
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil && (d.ID != k.device || d.Name == "") {
		err = ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil && !s.closed {
		// Bounded cache: expire first, then arbitrary eviction. This is not LRU.
		now := s.cfg.Now()
		for old, c := range s.cache {
			if !now.Before(c.expires) {
				delete(s.cache, old)
			}
		}
		if len(s.cache) >= s.cfg.MaxEntries {
			for old := range s.cache {
				delete(s.cache, old)
				break
			}
		}
		s.cache[k] = cached{clone(d), now.Add(s.cfg.TTL)}
	}
	f.device, f.err = clone(d), err
	delete(s.flights, k)
	close(f.done) // Publishes device and err to all waiters.
}

// Close rejects new work, cancels in-flight requests and joins owned goroutines.
// Providers must cooperate with context; Go cannot forcibly stop a goroutine.
func (s *Service) BeginDrain() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
}

func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	s.cancel()
	s.mu.Unlock()
	s.wg.Wait()
}
```

### `service_test.go`

```go
package gateway

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fetchFunc func(context.Context, string) (Device, error)

func (f fetchFunc) Fetch(ctx context.Context, id string) (Device, error) { return f(ctx, id) }

func newTestService(t *testing.T, p Provider, cfg Config) *Service {
	t.Helper()
	if cfg.TTL == 0 {
		cfg.TTL = time.Minute
	}
	if cfg.FetchTimeout == 0 {
		cfg.FetchTimeout = time.Second
	}
	if cfg.MaxEntries == 0 {
		cfg.MaxEntries = 2
	}
	s, err := NewService(context.Background(), map[string]Tenant{"a": {ProviderID: "one", Provider: p}, "b": {ProviderID: "two", Provider: p}}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestTenantScopedCacheTTLAndDefensiveCopy(t *testing.T) {
	var calls atomic.Int32
	var ticks atomic.Int64
	now := func() time.Time { return time.Unix(ticks.Load(), 0) }
	p := fetchFunc(func(_ context.Context, id string) (Device, error) {
		calls.Add(1)
		v := false
		return Device{ID: id, Name: "device", Online: &v}, nil
	})
	s := newTestService(t, p, Config{TTL: time.Second, Now: now})
	first, err := s.Get(t.Context(), "a", "x")
	if err != nil {
		t.Fatal(err)
	}
	*first.Online = true
	again, err := s.Get(t.Context(), "a", "x")
	if err != nil || *again.Online {
		t.Fatalf("cached alias: %+v %v", again, err)
	}
	if _, err = s.Get(t.Context(), "b", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("cross-tenant cache: %d", calls.Load())
	}
	ticks.Store(1) // At expiry, the entry is stale (not just after expiry).
	if _, err = s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expired entry reused: %d", calls.Load())
	}
	if _, err = s.Get(t.Context(), "missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

// observedContext closes waiting only after Get reaches its wait select.
// This is an explicit synchronization barrier, not a scheduling delay.
type observedContext struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

func (c *observedContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestCoalescingAndIndependentCallerCancellation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	p := fetchFunc(func(ctx context.Context, id string) (Device, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			return Device{ID: id, Name: "shared"}, nil
		case <-ctx.Done():
			return Device{}, ctx.Err()
		}
	})
	s := newTestService(t, p, Config{})
	caller, cancel := context.WithCancel(t.Context())
	defer cancel()
	first := make(chan error, 1)
	go func() { _, err := s.Get(caller, "a", "x"); first <- err }()
	<-started
	secondCtx := &observedContext{Context: t.Context(), waiting: make(chan struct{})}
	second := make(chan error, 1)
	go func() {
		d, err := s.Get(secondCtx, "a", "x")
		if err == nil && d.Name != "shared" {
			err = ErrInvalid
		}
		second <- err
	}()
	<-secondCtx.waiting
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	releaseOnce.Do(func() { close(release) })
	if err := <-second; err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("got %d fetches", calls.Load())
	}
}

func TestFailedOrMalformedWorkIsNotCached(t *testing.T) {
	var calls atomic.Int32
	p := fetchFunc(func(_ context.Context, id string) (Device, error) {
		switch calls.Add(1) {
		case 1:
			return Device{}, ErrUnavailable
		case 2:
			return Device{ID: "wrong", Name: "bad"}, nil
		default:
			return Device{ID: id, Name: "good"}, nil
		}
	})
	s := newTestService(t, p, Config{})
	if _, err := s.Get(t.Context(), "a", "x"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), "a", "x"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls=%d", calls.Load())
	}
}

func TestCacheCapacityAndClosedService(t *testing.T) {
	p := fetchFunc(func(_ context.Context, id string) (Device, error) { return Device{ID: id, Name: "ok"}, nil })
	s := newTestService(t, p, Config{MaxEntries: 2})
	for _, id := range []string{"a", "b", "c", "d"} {
		if _, err := s.Get(t.Context(), "a", id); err != nil {
			t.Fatal(err)
		}
	}
	s.mu.Lock()
	n := len(s.cache)
	s.mu.Unlock()
	if n > 2 {
		t.Fatalf("unbounded cache: %d", n)
	}
	s.BeginDrain()
	if _, err := s.Get(t.Context(), "a", "d"); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	s.Close()
	s.Close() // Safe repeated cleanup, including testing's Cleanup.
}

func TestSharedDeadlineAndShutdownJoin(t *testing.T) {
	started, finished := make(chan struct{}), make(chan struct{})
	p := fetchFunc(func(ctx context.Context, _ string) (Device, error) {
		close(started)
		<-ctx.Done()
		close(finished)
		return Device{}, ctx.Err()
	})
	s := newTestService(t, p, Config{FetchTimeout: 20 * time.Millisecond})
	_, err := s.Get(t.Context(), "a", "x")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	<-started
	<-finished
	s.Close()
	// A distinct service proves Close cancels work before its large work deadline.
	start2, finish2 := make(chan struct{}), make(chan struct{})
	p2 := fetchFunc(func(ctx context.Context, _ string) (Device, error) {
		close(start2)
		<-ctx.Done()
		close(finish2)
		return Device{}, ctx.Err()
	})
	s2 := newTestService(t, p2, Config{FetchTimeout: time.Hour})
	done := make(chan error, 1)
	go func() { _, err := s2.Get(t.Context(), "a", "x"); done <- err }()
	<-start2
	s2.Close()
	<-finish2
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConstructorAndCanceledCaller(t *testing.T) {
	if _, err := NewService(context.Background(), nil, Config{}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	var calls atomic.Int32
	s := newTestService(t, fetchFunc(func(context.Context, string) (Device, error) { calls.Add(1); return Device{}, nil }), Config{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Get(ctx, "a", "x"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("canceled caller started work")
	}
}
```

## Theo dõi một request

1. Handler kiểm tra identity qua dependency IdentityResolver rồi lấy tenant đáng tin.
2. Service chọn provider theo tenant và tạo key gồm tenant, provider account và device ID.
3. Cache hit còn TTL thì trả một bản copy; cache miss chờ chung fetch nếu cùng key đang chạy.
4. Fetch dùng context có deadline riêng của service. Caller hủy chỉ dừng chờ của caller ấy.
5. HTTP adapter đọc body có giới hạn, map schema và phân loại lỗi. Chỉ dữ liệu hợp lệ được cache.
6. Handler map lỗi sang HTTP status hoặc encode response chung.

## Những lựa chọn cần hiểu rõ

Cache và coalescing chỉ nằm trong một process. Cache có TTL và capacity, nhưng eviction khi đầy là chọn một entry bất kỳ, không phải LRU. Chưa có global concurrency limit hoặc distributed lease; muốn nhiều replicas cùng phối hợp phải thiết kế thêm scope và ownership ở ngoài RAM của một process.

Retry chỉ áp dụng cho read và một số status được chọn; hai attempts với backoff cố định nhỏ là policy minh họa, chưa có jitter hay Retry-After. Deadline tổng vẫn giới hạn shared work. Trong project thật, bạn cần chọn budget và retry policy theo contract của từng provider.

IdentityResolver ở đây là dependency để thay bằng trusted authentication integration. Bản học không thay OIDC/JWT verification bằng việc tin một header tenant. Authorization theo resource, durable sessions, Redis và control plane là những phần cần triển khai riêng khi mở rộng sang hệ thống tương tự Maestro đầy đủ.
