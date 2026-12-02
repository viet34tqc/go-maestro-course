# Buổi 040 — Acceptance, parity, tải và khôi phục toàn hệ thống

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [runtime và failure](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E08 — Vận hành và nghiệm thu](../../epics/08-van-hanh-va-nghiem-thu.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../039/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cần kết luận rõ requirement nào đã đáp ứng và còn thiếu gì trước bàn giao.

**Người hướng dẫn phân tích:** Ta map từng acceptance case tới boundary, môi trường và bằng chứng, thay vì suy từ số test xanh.

**Quyết định và trade-off:** Chỉ happy path nhanh nhưng bỏ rủi ro; acceptance/parity/failure/load matrix thêm công sức nhưng giới hạn kết luận đúng.

**Plan của bước này:** Gom AC các epic → xác định scenario/data/dependency → chạy harness phù hợp → phân loại pass/fail/skip/not-run → recovery/load plan.

**Nghiệm thu và điều cần quan sát:** Local probe không chứng minh full Maestro; workload, môi trường và hạn chế phải đi cùng kết quả.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn hợp nhất transport, identity, data và business thành một kế hoạch acceptance có bằng chứng. Bạn chạy được local scenario qua HTTP boundary, kiểm tra tenant/auth/provider và lifecycle action, rồi xác định phần nào còn cần Envoy, Keycloak, database thật và fault injection.

## 2. Fundamental concepts

Một hệ thống chỉ trả 200 cho happy path chưa tương đương Maestro. Rebuild phải bao gồm contract, authorization, tenant routing, provider mapping, asynchronous lifecycle, streaming, observability và deployment behavior. Inventory endpoint là đơn vị theo dõi coverage; mỗi operation cần parity evidence trước khi đánh dấu hoàn tất.

Local acceptance harness trong đáp án ghép module 033 với workflow 035 và real `httptest.Server`. Token tĩnh chỉ dùng trong test localhost để kiểm tra boundary order và business behavior. Nó không thay OIDC verification. Transport/proto/xDS thực lấy từ 017–024; authentication/session/storage thật lấy từ 025–032. `MILESTONE-SYSTEM.md` nối rõ các workspace và trạng thái kiểm tra.

Load test phải báo workload, concurrency, thời gian, response distribution và resource limits. Ba mươi goroutine trong test kiểm tra idempotency cạnh tranh, không chứng minh throughput production. Recovery test phải cho biết dữ liệu nào bền vững, dữ liệu nào cache, command nào có thể lặp lại và cơ chế reconcile.

## 3. Mental model

Đánh giá hệ thống theo các đường đi có đầu vào và kết quả mong đợi: request hợp lệ đi đúng tenant/provider; request sai bị chặn trước provider; command retry không nhân side effect; provider lỗi cho response đúng contract; connection cũ thoát khi drain; dependency phục hồi làm readiness trở lại mà không mất action accepted.

Mỗi tầng có bằng chứng khác nhau. Unit test chứng minh invariant của code. Integration test chứng minh protocol thật giữa hai thành phần. System test qua Envoy chứng minh routing, auth và transcoding đã nối. Parity test so với hệ thống cũ chứng minh behavior của operation cụ thể. Không gộp bốn bằng chứng thành một nhãn “done”.

## 4. Worked examples

Đáp án kiểm tra thiếu token 401, token tenant b đọc tenant a 403, forged `X-Tenant-ID` không đổi principal, read role không được ghi, provider không bị gọi cho denied request và repeated accepted action chỉ tạo một outbox event. Sau đó worker chuyển running → succeeded, tenant b không poll được action a và body operation không hợp lệ không ghi event.

Bước tiếp theo chạy cùng ý định test qua Envoy 18080/auth bridge thay vì test wrapper. Dùng token Keycloak có issuer/audience đúng và sai, API key không hợp lệ, session hết hạn, refresh replay và tenant spoof. Không thêm header tenant thủ công để vượt boundary rồi gọi đó là auth success.

Thực hiện failure matrix trong milestone: AO timeout, Redis down/restart, Postgres down/restart, xDS control unavailable với last-good snapshot, malformed update bị NACK, rolling core drain và slow consumer. Mỗi thử nghiệm có expected status, readiness và invariant dữ liệu. Nếu chưa dựng môi trường, ghi `not run` thay vì suy đoán.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func LocalBoundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p Principal
		switch r.Header.Get("Authorization") {
		case "Bearer a-reader":
			p = Principal{Tenant: "a", CanRead: true}
		case "Bearer a-writer":
			p = Principal{Tenant: "a", CanRead: true, CanWrite: true}
		case "Bearer b-writer":
			p = Principal{Tenant: "b", CanRead: true, CanWrite: true}
		default:
			http.Error(w, "unauthorized", 401)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}
```

Boundary này dùng token fixture công khai để kiểm tra acceptance trong lab. Khi ghép runtime identity, thay bằng principal đã được xác minh; test fixture không phải authentication dùng cho dữ liệu thật.

## 5. Why & Trade-offs

Một representative endpoint làm mẫu học tốt nhưng không phải coverage toàn API. Mỗi endpoint mới vẫn cần mapping và parity fixtures riêng, đặc biệt endpoint export CSV, binary HttpBody, pagination, async action và streaming.

Acceptance có giới hạn rõ ràng giúp ra quyết định đáng tin hơn bảng checklist toàn dấu tích. Chỉ công bố mức hoàn thành tương ứng bằng chứng thật: Go test đã chạy khác container runtime, container runtime khác deployed Kubernetes và deployed khác migrated endpoint parity.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn hợp nhất transport, identity, data và business thành một kế hoạch acceptance có bằng chứng. Bạn chạy được local scenario qua HTTP boundary, kiểm tra tenant/auth/provider và lifecycle action, rồi xác định phần nào còn cần Envoy, Keycloak, database thật và fault injection.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Chạy acceptance test với provider fake ở phía sau module, authorization boundary và action workflow; dùng request HTTP thật.

2. Giữ invariant denied request không gọi provider, repeated command không tạo duplicate outbox, foreign tenant không poll được action.

3. Hoàn tất matrix trong MILESTONE-SYSTEM.md với cột expected/observed/evidence. Chỉ đánh pass khi đã chạy đúng tầng tương ứng.

Chép `go.mod`, `solution.go`, `solution_test.go` từ lời giải vào cùng thư mục nếu muốn đối chiếu sau khi tự làm. Chạy `go test -race -count=1 ./...`; kết quả mong đợi là các invariant đều pass, không có race report. Dependency graph dùng Go directive 1.25.0 nhưng các phiên bản transitive có thể yêu cầu toolchain mới hơn; môi trường xác minh dùng Go 1.26.5 và cache đã có sẵn. Giữ go.sum khi thực hành; không dùng `@latest`.

### 5. Why & Trade-offs

Một test chỉ chứng minh đường đi đã thực thi. Trong báo cáo, ghi command, toolchain, dependency graph, kết quả và những tầng chưa chạy. Đừng thay việc kiểm tra protocol bằng một assertion chỉ so lại struct vừa tạo.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### 1. Learning objectives

Lời giải tập trung vào invariant của bài: Giữ invariant denied request không gọi provider, repeated command không tạo duplicate outbox, foreign tenant không poll được action.

### 2. Fundamental concepts

Các file bên dưới là source hoàn chỉnh của một package độc lập. Chép mỗi code block vào đúng tên file ở tiêu đề trong một thư mục mới. Không gộp source của các buổi khác nhau vào cùng package vì một số tên kiểu được lặp lại. `go.mod` giữ graph đã pin của bộ integration tham chiếu, bao gồm một số dependency gián tiếp để tránh chọn nhầm version chưa cache. Khi có mạng và dùng lab riêng, chạy `go mod tidy` rồi giữ cả go.mod và go.sum.

### 3. Mental model

Đọc test trước: nó tạo đầu vào thật ở boundary phù hợp, chờ kết quả và kiểm tra side effect. Fake chỉ thay hệ thống ngoài; logic authorization, mapping và lifecycle vẫn chạy trong code được học.

### 4. Worked examples

#### `go.mod`

```go
module example.com/learn/maestro-business

go 1.25.0

require (
	github.com/alicebob/miniredis/v2 v2.38.0
	github.com/gorilla/websocket v1.5.3
	github.com/prometheus/client_golang v1.23.2
	github.com/redis/go-redis/v9 v9.19.0
	go.opentelemetry.io/otel v1.45.0
	go.opentelemetry.io/otel/sdk v1.45.0
	go.opentelemetry.io/otel/trace v1.45.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
)

require github.com/go-jose/go-jose/v4 v4.1.4 // indirect

require (
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coreos/go-oidc/v3 v3.20.0
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.66.1 // indirect
	github.com/prometheus/procfs v0.21.1 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/metric v1.45.0 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.yaml.in/yaml/v2 v2.4.2 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/oauth2 v0.36.0
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5 // indirect
)
```

#### `solution.go`

```go
package course

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

var ErrDenied = errors.New("access denied")
var ErrInvalid = errors.New("invalid request")

type Principal struct {
	Tenant            string
	CanRead, CanWrite bool
}
type principalKey struct{}

// Chỉ trusted interceptor hoặc verified OIDC boundary được gọi hàm này.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
func authorize(ctx context.Context, tenant string, write bool) error {
	p, ok := ctx.Value(principalKey{}).(Principal)
	if !ok || tenant == "" || p.Tenant != tenant {
		return ErrDenied
	}
	if write && !p.CanWrite || !write && !p.CanRead {
		return ErrDenied
	}
	return nil
}

type Device struct{ ID, Tenant, Model string }
type DeviceRepository interface {
	Get(context.Context, string, string) (Device, error)
}
type DeviceModule struct{ Repository DeviceRepository }

func (m DeviceModule) Get(ctx context.Context, tenant, id string) (Device, error) {
	if err := authorize(ctx, tenant, false); err != nil {
		return Device{}, err
	}
	if id == "" {
		return Device{}, ErrInvalid
	}
	d, err := m.Repository.Get(ctx, tenant, id)
	if err != nil {
		return Device{}, err
	}
	// Defense in depth: adapter không được trả nhầm dữ liệu tenant khác.
	if d.Tenant != tenant {
		return Device{}, ErrDenied
	}
	return d, nil
}

var ErrConflict = errors.New("idempotency key conflicts with payload")
var ErrTransition = errors.New("invalid transition")

type Action struct {
	ID, Tenant, Device, Payload, State string
	Version                            int
}
type Event struct {
	ID, ActionID, Tenant string
	Delivered            bool
}
type Actions struct {
	mu     sync.Mutex
	next   int
	byKey  map[string]Action
	events map[string]Event
}

func NewActions() *Actions { return &Actions{byKey: map[string]Action{}, events: map[string]Event{}} }

// Tenant và key được encode không nhập nhằng bằng độ dài, tránh key collision.
func actionKey(tenant, key string) string { return fmt.Sprintf("%d:%s%s", len(tenant), tenant, key) }
func (s *Actions) Submit(tenant, key, device, payload string) (Action, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := actionKey(tenant, key)
	if tenant == "" || key == "" || device == "" {
		return Action{}, errors.New("missing identity")
	}
	if a, ok := s.byKey[k]; ok {
		if a.Payload != payload || a.Device != device {
			return Action{}, ErrConflict
		}
		return a, nil
	}
	s.next++
	a := Action{ID: fmt.Sprint(s.next), Tenant: tenant, Device: device, Payload: payload, State: "queued", Version: 1}
	s.byKey[k] = a
	s.events[a.ID] = Event{ID: a.ID, ActionID: a.ID, Tenant: tenant}
	return a, nil
}
func (s *Actions) Poll(tenant, key string) (Action, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.byKey[actionKey(tenant, key)]
	return a, ok
}
func (s *Actions) Move(tenant, key string, version int, to string) (Action, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := actionKey(tenant, key)
	a, ok := s.byKey[k]
	allowed := a.State == "queued" && to == "running" || a.State == "running" && (to == "succeeded" || to == "failed")
	if !ok || a.Version != version || !allowed {
		return Action{}, ErrTransition
	}
	a.State = to
	a.Version++
	s.byKey[k] = a
	return a, nil
}
func (s *Actions) Pending() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Event{}
	for _, e := range s.events {
		if !e.Delivered {
			out = append(out, e)
		}
	}
	return out
}
func (s *Actions) Ack(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.events[id]
	if ok {
		e.Delivered = true
		s.events[id] = e
	}
}

// LocalBoundary chỉ dùng token cố định trong test chạy trên localhost.
// Trong deployment thật, thay bằng verified identity boundary của 025–032.
func LocalBoundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p Principal
		switch r.Header.Get("Authorization") {
		case "Bearer a-reader":
			p = Principal{Tenant: "a", CanRead: true}
		case "Bearer a-writer":
			p = Principal{Tenant: "a", CanRead: true, CanWrite: true}
		case "Bearer b-writer":
			p = Principal{Tenant: "b", CanRead: true, CanWrite: true}
		default:
			http.Error(w, "unauthorized", 401)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}
func API(module DeviceModule, actions *Actions) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tenants/{tenant}/devices/{device}", func(w http.ResponseWriter, r *http.Request) {
		d, err := module.Get(r.Context(), r.PathValue("tenant"), r.PathValue("device"))
		if err != nil {
			http.Error(w, "denied or unavailable", 403)
			return
		}
		json.NewEncoder(w).Encode(d)
	})
	mux.HandleFunc("POST /tenants/{tenant}/devices/{device}/actions", func(w http.ResponseWriter, r *http.Request) {
		tenant := r.PathValue("tenant")
		if authorize(r.Context(), tenant, true) != nil {
			http.Error(w, "forbidden", 403)
			return
		}
		if _, err := module.Get(r.Context(), tenant, r.PathValue("device")); err != nil {
			http.Error(w, "device unavailable", 404)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		var body struct {
			Operation string `json:"operation"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || body.Operation != "reboot" {
			http.Error(w, "invalid action", 400)
			return
		}
		a, err := actions.Submit(tenant, r.Header.Get("Idempotency-Key"), r.PathValue("device"), body.Operation)
		if err != nil {
			code := 400
			if err == ErrConflict {
				code = 409
			}
			http.Error(w, "rejected", code)
			return
		}
		w.Header().Set("Location", "/tenants/"+tenant+"/actions/"+r.Header.Get("Idempotency-Key"))
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(a)
	})
	mux.HandleFunc("GET /tenants/{tenant}/actions/{key}", func(w http.ResponseWriter, r *http.Request) {
		tenant := r.PathValue("tenant")
		if authorize(r.Context(), tenant, false) != nil {
			http.Error(w, "forbidden", 403)
			return
		}
		a, ok := actions.Poll(tenant, strings.TrimSpace(r.PathValue("key")))
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(a)
	})
	return LocalBoundary(mux)
}
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type provider40 struct {
	mu    sync.Mutex
	calls int
}

func (p *provider40) Get(ctx context.Context, tenant, id string) (Device, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return Device{Tenant: tenant, ID: id, Model: "fake-provider-model"}, nil
}
func TestSystemAcceptance(t *testing.T) {
	p := &provider40{}
	actions := NewActions()
	ts := httptest.NewServer(API(DeviceModule{Repository: p}, actions))
	defer ts.Close()
	request := func(method, path, token, key, body string) int {
		req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("X-Tenant-ID", "b")
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	device := "/tenants/a/devices/d1"
	action := device + "/actions"
	for _, tc := range []struct {
		token, path string
		code        int
	}{{"", device, 401}, {"Bearer b-writer", device, 403}, {"Bearer a-reader", device, 200}} {
		if code := request("GET", tc.path, tc.token, "", ""); code != tc.code {
			t.Fatal(tc, code)
		}
	}
	if p.calls != 1 {
		t.Fatal("denied request reached provider", p.calls)
	}
	if code := request("POST", action, "Bearer a-reader", "k", `{"operation":"reboot"}`); code != 403 {
		t.Fatal(code)
	}
	var wg sync.WaitGroup
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest("POST", ts.URL+action, strings.NewReader(`{"operation":"reboot"}`))
			req.Header.Set("Authorization", "Bearer a-writer")
			req.Header.Set("Idempotency-Key", "k")
			res, err := ts.Client().Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			var a Action
			if json.NewDecoder(res.Body).Decode(&a) != nil || res.StatusCode != 202 || a.ID != "1" {
				t.Error("non-idempotent acceptance", res.StatusCode, a)
			}
		}()
	}
	wg.Wait()
	if len(actions.Pending()) != 1 {
		t.Fatal("duplicate commands")
	}
	a, _ := actions.Poll("a", "k")
	a, err := actions.Move("a", "k", a.Version, "running")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = actions.Move("a", "k", a.Version, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if code := request("GET", "/tenants/a/actions/k", "Bearer b-writer", "", ""); code != 403 {
		t.Fatal(code)
	}
	if code := request("GET", "/tenants/a/actions/k", "Bearer a-reader", "", ""); code != 200 {
		t.Fatal(code)
	}
	// Một key mới không được ảnh hưởng polling của command cũ.
	for i := range 10 {
		if code := request("POST", action, "Bearer a-writer", fmt.Sprint("next", i), `{"operation":"bad"}`); code != 400 {
			t.Fatal(code)
		}
	}
	if len(actions.Pending()) != 1 {
		t.Fatal("invalid action wrote outbox")
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

### 5. Why & Trade-offs

Một representative endpoint làm mẫu học tốt nhưng không phải coverage toàn API. Mỗi endpoint mới vẫn cần mapping và parity fixtures riêng, đặc biệt endpoint export CSV, binary HttpBody, pagination, async action và streaming.

Acceptance có giới hạn rõ ràng giúp ra quyết định đáng tin hơn bảng checklist toàn dấu tích. Chỉ công bố mức hoàn thành tương ứng bằng chứng thật: Go test đã chạy khác container runtime, container runtime khác deployed Kubernetes và deployed khác migrated endpoint parity.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
