# Buổi 032 — Milestone identity và data: nối trust boundary vào gateway đã dựng

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E05 — Dữ liệu và tích hợp](../../epics/05-du-lieu-va-tich-hop.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../031/BAI-HOC.md) · [Session tiếp](../033/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Login, policy và lookup phải đi qua cùng một request thay vì chỉ đúng trong lab riêng.

**Người hướng dẫn phân tích:** Integration yêu cầu giữ API của transport và truyền trusted scope xuyên đến repository/provider.

**Quyết định và trade-off:** Ghép bằng fixture dễ chạy nhưng bỏ trust path; wiring thật thêm dependencies/provisioning, cho thấy ranh giới thực của hệ.

**Plan của bước này:** Chuẩn bị workspace siblings → migrations/provision tenant → assemble identity/authz/backend → chọn SQL hoặc foundation lookup → smoke các case.

**Nghiệm thu và điều cần quan sát:** Thiếu credential, sai quyền và session logout bị từ chối; DB/Redis/OIDC thật cần evidence riêng, không đánh đồng skip với pass.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn ráp được OIDC callback, Redis session, policy ext_authz, tenant-scoped PostgreSQL repository và backend gRPC thành một chương trình có dependency rõ ràng. Bạn giữ canonical API của buổi 024, thay tenant fixture bằng danh tính xác minh và chứng minh request thiếu credential, sai quyền hoặc session đã logout bị từ chối. Bạn phân loại đúng phần đã test trong process và phần cần smoke test với service thật.

## 2. Fundamental concepts

Chương trình ở buổi này có module `example.com/learn/identity032`, package lab và command `cmd/gateway`. Nó dùng module transport của buổi 024 qua local replace; generated protobuf vẫn là `course.v1.DeviceService/GetDevice` và REST vẫn là `/v1/devices/{device_id}`. Backend lookup lấy dữ liệu bằng Repository đã có tenant predicate; ID của schema bài này là số nên URL mẫu dùng 1.

`Assemble` chạy Goose rồi tạo GORM repository trên sql.DB dùng pgx driver. `ProvisionTenant` là bước provisioning có chủ ý, không tin một tenant mới do browser tự gửi. OIDC callback chỉ chấp nhận tenant đã cấu hình và đã tồn tại trong database. Pending login được mã hóa ở Redis, bind browser và consume bằng compare-and-delete nên replica khác hoàn tất được callback.

`SecureSnapshot` lấy snapshot của transport, loại Lua gán tenant-a fixture, chèn ext_authz trước transcoder và thêm cluster authz. Nhánh allow ghi đè header tenant/user/role và internal boundary token; backend yêu cầu token này trước interceptor đọc tenant metadata. TLS listener của Envoy là 18445 để Secure cookie được browser gửi; listener của user routes là 18444.

Command còn có COURSE_BACKEND_MODE=foundation: giữ cùng Authorizer và trusted interceptors, nhưng DeviceServer.Lookup dùng bridge.Lookup của transport-foundation để gọi Service.Get, HTTPProvider AO/CC và cache đã học ở foundation. Module cần bốn sibling foundation, transport, transport-foundation, identity; phần này được compile cùng command, không phải gợi ý chừa hàm chưa viết. Mặc định mode sql đọc GORM repository trực tiếp.

## 3. Mental model

Có hai đường liên quan nhau nhưng không đồng nhất. Đường login là browser → user routes → IdP → callback → Redis session. Đường gọi API là browser cookie → Envoy → ext_authz → Redis → repository/policy → trusted header → transcoder → gRPC interceptor → repository. Không đoạn nào được lấy tenant client tự khai để thay thế credential thiếu.

Trong test gRPC, `Forward` thay toàn bộ outgoing metadata bằng dữ liệu principal và internal token, vẫn giữ context cancellation. Trong đường Envoy live, CheckResponse thực hiện vai trò tương đương bằng header overwrite. Trust token chỉ là credential cho hop nội bộ của lab; sản phẩm có signed identity assertion và network boundary rộng hơn. Không coi helper Forward là bằng chứng đã xác thực nếu caller tự tạo principal.

## 4. Worked examples

Test mặc định thực sự chạy JWKS HTTP fixture, ký và verify RSA JWT, Redis protocol fixture, session encryption, gRPC bufconn và policy protobuf. Test tích hợp database chỉ chạy khi có DSN; nó migrate, provision tenant, insert device, authorize GET, deny PATCH cho reader và deny sau logout. Test snapshot kiểm tra filter order, bỏ Lua fixture, thêm authz cluster và cấu hình TLS ở protobuf.

Command đầy đủ ở lời giải bind xDS, authorization gRPC và backend, rồi phục vụ user routes qua TLS. Nó thay cặp cmd/control và cmd/backend của buổi 024 trong profile identity; không chạy cả hai bộ command cùng lúc vì trùng port. Bootstrap Envoy vẫn lấy xDS với node ID course-envoy. File MILESTONE-IDENTITY-DATA.md có lệnh bố trí module, certificate, DSN và smoke positive/negative rõ ràng.

Test tích lũy TestVerifiedSessionToFoundationHTTPAndCache thực sự đi từ session Redis đã đọc, qua gRPC canonical, bridge và Service.Get đến HTTP provider fixture; hai lần đọc chỉ gọi provider một lần, giữ Online=false có mặt và từ chối tạo principal sau logout. Nó chưa bao gồm Envoy runtime hoặc SQL ownership của mode foundation; hai ranh giới đó được kiểm tra riêng bằng snapshot test và DSN-gated SQL test.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (p Policy) Allow(who Principal, resource Resource, method string) bool {
	if !p.Fresh || who.Subject == "" || who.Tenant == "" || who.Tenant != resource.Tenant {
		return false
	}
	for _, r := range who.Roles {
		if method == "GET" && (r == "reader" || r == "operator") {
			return true
		}
		if method == "PATCH" && r == "operator" {
			return true
		}
	}
	return false
}
```

Đây là policy được dùng lại trong chương trình ghép. Chính sách chỉ có tác dụng khi Authorizer và trusted-hop interceptor thật sự nằm trên request path; vì vậy milestone còn kiểm tra snapshot filter order và gRPC metadata.

## 5. Why & Trade-offs

Mốc này chạy policy tĩnh reader/operator; không giả định đã có policy snapshot cập nhật từ database. Tenant routing của transport vẫn chỉ có tenant-a và tenant-b. Backend SQL minh họa repository thật, còn provider AO/CC và cache của foundation có thể được nối bằng Lookup hook được giải thích riêng; không tuyên bố schema lab đã giống hoàn toàn dữ liệu nghiệp vụ hiện tại.

Refresh route dùng lease/CAS của buổi 028, giữ absolute expiry và không retry mù khi token endpoint lỗi. Logout thu hồi session local ngay; chưa triển khai Keycloak back-channel logout, token family revocation hay epochs của sản phẩm. Nếu refresh response không có ID token, role trong session giữ nguyên, nên thay đổi role ở IdP chưa tự có hiệu lực trước lần xác thực lại. Những giới hạn này là hành vi cụ thể cần quyết định khi mở rộng, không phải lỗi đã được test live rồi bỏ qua.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Extract toàn bộ file ở lời giải thành module identity, đặt cạnh module transport của 024.
2. Đọc main và nối từng dependency: Redis → session, sql.DB → Goose/GORM, session → principal, principal/resource → policy, decision → Envoy header, trusted header → gRPC tenant.
3. Chạy suite mặc định, sau đó suite có COURSE_DATABASE_DSN nếu có PostgreSQL lab. Ghi riêng các test Skip.
4. Dựng runtime theo MILESTONE-IDENTITY-DATA.md. Chạy fixture profile trước để kiểm tra Envoy/session/data; không gọi fixture đó là OIDC login.
5. Với Keycloak live và TLS trust đã cấu hình, login bằng authorization code và tạo session qua callback thật. Kiểm tra callback replay thất bại.
6. Smoke GET hợp lệ, thiếu cookie, header tenant giả, reader PATCH, tenant không có resource và session đã logout. Thu thập status cùng bằng chứng không lộ credential.

### Điều kiện hoàn thành

Bạn giải thích được vì sao từng test âm tính phải bị từ chối, chạy được `go test -race -v ./...` và ghi lại test nào Skip. Không sửa production source, không đọc file .env và không dùng credential của môi trường thật cho lab.

### Gợi ý tự đánh giá

Nếu một nhánh trả lỗi, hãy chỉ ra credential hoặc invariant nào chưa được chứng minh. Nếu bài cần dịch vụ ngoài, phân biệt rõ code đã compile, test fixture đã chạy và integration nào còn cần môi trường do bạn cấu hình.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

Lời giải dùng thư viện thật với phiên bản pin từ source và module cache hiện có; đây không phải tuyên bố phiên bản mới nhất. Tạo các file dưới đây trong một thư mục riêng. Các file _test.go cùng package là fixture/test, không được mang vào binary production.

#### `go.mod`

```gomod
module example.com/learn/identity032

go 1.25.7

require (
	github.com/alicebob/miniredis/v2 v2.38.0
	github.com/coreos/go-oidc/v3 v3.20.0
	github.com/envoyproxy/go-control-plane/envoy v1.37.0
	github.com/go-jose/go-jose/v4 v4.1.4
	github.com/jackc/pgx/v5 v5.10.0
	github.com/pressly/goose/v3 v3.27.3
	github.com/redis/go-redis/v9 v9.19.0
	golang.org/x/oauth2 v0.36.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
	gorm.io/driver/postgres v1.6.2
	gorm.io/gorm v1.31.2
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/envoyproxy/go-control-plane v0.14.0
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
	go.opentelemetry.io/otel/sdk/metric v1.45.0
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)

require (
	cel.dev/expr v0.25.2 // indirect
	github.com/envoyproxy/go-control-plane/ratelimit v0.1.0 // indirect
)

require (
	example.com/learn/maestro-gateway v0.0.0
	example.com/learn/maestro-transport v0.0.0
	example.com/learn/transport-foundation v0.0.0
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mfridman/interpolate v0.0.2 // indirect
	github.com/sethvargo/go-retry v0.4.0 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace example.com/learn/maestro-transport => ../transport

replace example.com/learn/transport-foundation => ../transport-foundation

replace example.com/learn/maestro-gateway => ../foundation
```

#### `authorization.go`

```go
package lab

import (
	"context"
	"errors"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	auth "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	kind "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	status "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"net/http"
	"strings"
)

type Resource struct{ ID, Tenant string }
type Policy struct{ Fresh bool }

func (p Policy) Allow(who Principal, resource Resource, method string) bool {
	if !p.Fresh || who.Subject == "" || who.Tenant == "" || who.Tenant != resource.Tenant {
		return false
	}
	for _, r := range who.Roles {
		if method == "GET" && (r == "reader" || r == "operator") {
			return true
		}
		if method == "PATCH" && r == "operator" {
			return true
		}
	}
	return false
}

type Authorizer struct {
	auth.UnimplementedAuthorizationServer
	Resolve        func(context.Context, http.Header) (Principal, error)
	Lookup         func(context.Context, Principal, string) (Resource, error)
	Policy         Policy
	BoundarySecret string
}

func denied(code codes.Code) *auth.CheckResponse {
	return &auth.CheckResponse{Status: &status.Status{Code: int32(code)}, HttpResponse: &auth.CheckResponse_DeniedResponse{DeniedResponse: &auth.DeniedHttpResponse{Status: &kind.HttpStatus{Code: kind.StatusCode_Forbidden}}}}
}
func (a *Authorizer) Check(ctx context.Context, in *auth.CheckRequest) (*auth.CheckResponse, error) {
	req := in.GetAttributes().GetRequest().GetHttp()
	if req == nil {
		return denied(codes.PermissionDenied), nil
	}
	headers := make(http.Header)
	for k, v := range req.GetHeaders() {
		headers.Set(k, v)
	}
	who, e := a.Resolve(ctx, headers)
	if e != nil {
		return denied(codes.Unauthenticated), nil
	}
	path := strings.SplitN(req.GetPath(), "?", 2)[0]
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 3 || parts[0] != "v1" || parts[1] != "devices" || parts[2] == "" {
		return denied(codes.PermissionDenied), nil
	}
	resource, e := a.Lookup(ctx, who, parts[2])
	if e != nil || !a.Policy.Allow(who, resource, req.GetMethod()) {
		return denied(codes.PermissionDenied), nil
	}
	opts := []*core.HeaderValueOption{}
	for _, pair := range [][2]string{{"x-user-id", who.Subject}, {"x-tenant-id", who.Tenant}, {"x-user-roles", strings.Join(who.Roles, ",")}} {
		opts = append(opts, &core.HeaderValueOption{Header: &core.HeaderValue{Key: pair[0], Value: pair[1]}, AppendAction: core.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD})
	}
	if len(a.BoundarySecret) >= 32 {
		opts = append(opts, &core.HeaderValueOption{Header: &core.HeaderValue{Key: "x-course-boundary-token", Value: a.BoundarySecret}, AppendAction: core.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD})
	}
	return &auth.CheckResponse{Status: &status.Status{Code: int32(codes.OK)}, HttpResponse: &auth.CheckResponse_OkResponse{OkResponse: &auth.OkHttpResponse{Headers: opts}}}, nil
}

// BearerResolver is for a configured API-token issuer/audience, never for browser ID tokens.
func BearerResolver(a *Authenticator) func(context.Context, http.Header) (Principal, error) {
	return func(ctx context.Context, h http.Header) (Principal, error) {
		s := h.Get("Authorization")
		if !strings.HasPrefix(s, "Bearer ") {
			return Principal{}, errors.New("bearer required")
		}
		return a.Verify(ctx, strings.TrimPrefix(s, "Bearer "))
	}
}
```

#### `authorization_test.go`

```go
package lab

import (
	"context"
	"errors"
	auth "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	"google.golang.org/grpc/codes"
	"net/http"
	"testing"
)

func request(method, path string) *auth.CheckRequest {
	return &auth.CheckRequest{Attributes: &auth.AttributeContext{Request: &auth.AttributeContext_Request{Http: &auth.AttributeContext_HttpRequest{Method: method, Path: path, Headers: map[string]string{"x-tenant-id": "forged", "x-user-roles": "operator"}}}}}
}
func TestPolicyAndExtAuthz(t *testing.T) {
	who := Principal{Subject: "u", Tenant: "tenant-a", Roles: []string{"reader"}}
	a := &Authorizer{Policy: Policy{Fresh: true}, Resolve: func(context.Context, http.Header) (Principal, error) { return who, nil }, Lookup: func(context.Context, Principal, string) (Resource, error) { return Resource{"d1", "tenant-a"}, nil }}
	response, e := a.Check(context.Background(), request("GET", "/v1/devices/d1"))
	if e != nil || response.Status.Code != int32(codes.OK) {
		t.Fatal(response, e)
	}
	if response.GetOkResponse().Headers[1].Header.Value != "tenant-a" {
		t.Fatal("forged tenant")
	}
	for _, test := range []struct {
		method, tenant string
		fresh          bool
	}{{"PATCH", "tenant-a", true}, {"GET", "tenant-b", true}, {"GET", "tenant-a", false}} {
		who.Tenant = test.tenant
		a.Policy.Fresh = test.fresh
		r, e := a.Check(context.Background(), request(test.method, "/v1/devices/d1"))
		if e != nil || r.Status.Code == int32(codes.OK) {
			t.Fatal(r, e)
		}
	}
	a.Resolve = func(context.Context, http.Header) (Principal, error) { return Principal{}, errors.New("bad identity") }
	r, _ := a.Check(context.Background(), request("GET", "/v1/devices/d1"))
	if r.Status.Code != int32(codes.Unauthenticated) {
		t.Fatal(r)
	}
}
```

#### `cmd/fixture/main.go`

```go
// fixture is an explicit local teaching tool. It is not a login endpoint.
package main

import (
	"context"
	lab "example.com/learn/identity032"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
	"time"
)

func main() {
	if os.Getenv("COURSE_FIXTURE") != "local-only" {
		log.Fatal("set COURSE_FIXTURE=local-only explicitly")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:16379"
	}
	r := redis.NewClient(&redis.Options{Addr: addr})
	defer r.Close()
	key := os.Getenv("COURSE_SESSION_KEY")
	if len(key) != 32 {
		log.Fatal("32-byte COURSE_SESSION_KEY required")
	}
	s, e := lab.NewStore(r, []byte(key))
	if e != nil {
		log.Fatal(e)
	}
	tenant := os.Getenv("COURSE_FIXTURE_TENANT")
	if tenant == "" {
		tenant = "tenant-a"
	}
	id, e := s.Create(ctx, lab.Session{Subject: "fixture-user", Tenant: tenant, Roles: []string{"reader"}, CSRF: "course-local-fixture-csrf", ExpiresAt: time.Now().Add(15 * time.Minute)})
	if e != nil {
		log.Fatal(e)
	}
	fmt.Printf("%s=%s\n", lab.CookieName, id)
}
```

#### `cmd/gateway/main.go`

```go
package main

import (
	"context"
	"errors"
	lab "example.com/learn/identity032"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	bridge "example.com/learn/transport-foundation"
	auth "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	key := os.Getenv("COURSE_SESSION_KEY")
	secret := os.Getenv("COURSE_BOUNDARY_TOKEN")
	if len(key) != 32 || len(secret) < 32 {
		return errors.New("32-byte session key and boundary token required")
	}
	startup, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	db, e := lab.Open(startup, os.Getenv("COURSE_DATABASE_DSN"))
	if e != nil {
		return e
	}
	defer db.Close()
	redisClient := redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "127.0.0.1:16379")})
	defer redisClient.Close()
	if e = redisClient.Ping(startup).Err(); e != nil {
		return e
	}
	store, e := lab.NewStore(redisClient, []byte(key))
	if e != nil {
		return e
	}
	var boundary *lab.OIDCBoundary
	if issuer := os.Getenv("COURSE_OIDC_ISSUER"); issuer != "" {
		boundary, e = lab.NewOIDCBoundary(startup, lab.OIDCInputs{Issuer: issuer, ClientID: "course-web", RedirectURL: env("COURSE_CALLBACK_URL", "https://localhost:18444/auth/callback")})
		if e != nil {
			return e
		}
	}
	app, e := lab.Assemble(startup, db, store, boundary, env("COURSE_ORIGIN", "https://localhost:18445"), env("COURSE_TENANT", "tenant-a"))
	if e != nil {
		return e
	}
	app.BoundarySecret = secret
	if e = app.ProvisionTenant(startup); e != nil {
		return e
	}
	// Public development fixture. Tenant membership still comes exclusively from a verified session.
	if _, e = db.ExecContext(startup, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,1,'course-router') ON CONFLICT DO NOTHING`, app.Tenant); e != nil {
		return e
	}
	descriptor, e := os.ReadFile(env("COURSE_DESCRIPTOR_PATH", "../transport/api/course.pb"))
	if e != nil {
		return e
	}
	backendPort, e := strconv.ParseUint(env("BACKEND_PORT", "19090"), 10, 32)
	if e != nil {
		return e
	}
	authzPort, e := strconv.ParseUint(env("AUTHZ_PORT", "19091"), 10, 32)
	if e != nil {
		return e
	}
	service := transport.Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: env("BACKEND_HOST", "127.0.0.1"), Port: uint32(backendPort), Descriptor: descriptor}
	var registry transport.Registry
	if e = registry.Register(service); e != nil {
		return e
	}
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	snapshot, e := lab.SecureSnapshot("identity-1", service, env("COURSE_TLS_CERT", "configs/dev.crt"), env("COURSE_TLS_KEY", "configs/dev.key"), env("AUTHZ_HOST", "127.0.0.1"), uint32(authzPort))
	if e != nil {
		return e
	}
	if e = snapshots.SetSnapshot(ctx, "course-envoy", snapshot); e != nil {
		return e
	}
	xds := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(xds, server.NewServer(ctx, snapshots, server.CallbackFuncs{}))
	authServer := grpc.NewServer()
	auth.RegisterAuthorizationServer(authServer, app.Authorizer())
	backend := grpc.NewServer(grpc.ChainUnaryInterceptor(lab.TrustedUnary(secret), transport.TenantFromTrustedMetadata))
	lookup := func(ctx context.Context, id, tenant string) (*pb.Device, error) {
		n, e := strconv.ParseInt(id, 10, 64)
		if e != nil {
			return nil, status.Error(codes.InvalidArgument, "numeric device id required")
		}
		d, e := app.Repo.Get(ctx, tenant, n)
		if e != nil {
			return nil, status.Error(codes.Unavailable, "repository unavailable")
		}
		if d == nil {
			return nil, status.Error(codes.NotFound, "device absent")
		}
		return &pb.Device{DeviceId: id, TenantId: d.TenantID, DisplayName: d.Name}, nil
	}

	mode := env("COURSE_BACKEND_MODE", "sql")
	if mode != "sql" && mode != "foundation" {
		return errors.New("COURSE_BACKEND_MODE must be sql or foundation")
	}
	if mode == "foundation" {
		httpTransport := http.DefaultTransport.(*http.Transport).Clone()
		httpTransport.ResponseHeaderTimeout = time.Second
		defer httpTransport.CloseIdleConnections()
		client := &http.Client{Transport: httpTransport, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		ao, e := gateway.NewHTTPProvider(env("AO_URL", "http://127.0.0.1:18081"), client, "ao")
		if e != nil {
			return e
		}
		cc, e := gateway.NewHTTPProvider(env("CC_URL", "http://127.0.0.1:18082"), client, "cc")
		if e != nil {
			return e
		}
		svc, e := gateway.NewService(ctx, map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: ao}, "tenant-b": {ProviderID: "cc-account-b", Provider: cc}}, gateway.Config{TTL: time.Second, FetchTimeout: 2 * time.Second, MaxEntries: 256})
		if e != nil {
			return e
		}
		defer svc.Close()
		lookup = bridge.Lookup(svc)
	}
	pb.RegisterDeviceServiceServer(backend, transport.DeviceServer{Lookup: lookup})
	// Bind all sockets before starting goroutines so a startup failure cannot leave partial services alive.
	var listeners []net.Listener
	for _, address := range []string{env("XDS_ADDR", "127.0.0.1:18000"), env("AUTHZ_ADDR", "127.0.0.1:19091"), env("GRPC_ADDR", "127.0.0.1:19090")} {
		l, err := net.Listen("tcp", address)
		if err != nil {
			for _, open := range listeners {
				open.Close()
			}
			return err
		}
		listeners = append(listeners, l)
	}
	defer func() {
		for _, l := range listeners {
			l.Close()
		}
	}()
	results := make(chan error, 4)
	for i, s := range []*grpc.Server{xds, authServer, backend} {
		go func(i int, s *grpc.Server) { results <- transport.Run(ctx, listeners[i], s) }(i, s)
	}
	hs := &http.Server{Addr: env("USER_HTTPS_ADDR", "127.0.0.1:18444"), Handler: app.Routes(), ReadHeaderTimeout: 2 * time.Second}
	go func() {
		err := hs.ListenAndServeTLS(env("COURSE_TLS_CERT", "configs/dev.crt"), env("COURSE_TLS_KEY", "configs/dev.key"))
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		results <- err
	}()
	var first error
	received := 0
	select {
	case <-ctx.Done():
	case first = <-results:
		received = 1
	}
	cancel()
	shutdown, c := context.WithTimeout(context.Background(), 3*time.Second)
	defer c()
	if e = hs.Shutdown(shutdown); e != nil {
		hs.Close()
	}
	for received < 4 {
		select {
		case err := <-results:
			received++
			if first == nil && err != nil {
				first = err
			}
		case <-shutdown.Done():
			xds.Stop()
			authServer.Stop()
			backend.Stop()
			if first == nil {
				first = shutdown.Err()
			}
			return first
		}
	}
	return first
}
```

#### `compose.yaml`

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_DB: course
      POSTGRES_USER: course
      POSTGRES_PASSWORD: course-dev-only
    ports: ["127.0.0.1:15432:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U course -d course"]
      interval: 2s
      timeout: 2s
      retries: 20
    tmpfs: ["/var/lib/postgresql/data"]
  redis:
    image: redis:7-alpine
    command: ["redis-server", "--appendonly", "no"]
    ports: ["127.0.0.1:16379:6379"]
  keycloak:
    image: quay.io/keycloak/keycloak:26.2
    profiles: ["live-idp"]
    user: "0:0"
    command:
      - start-dev
      - --import-realm
      - --http-enabled=false
      - --https-port=8443
      - --https-certificate-file=/opt/keycloak/conf/dev.crt
      - --https-certificate-key-file=/opt/keycloak/conf/dev.key
      - --hostname=https://localhost:18443
    environment:
      KC_BOOTSTRAP_ADMIN_USERNAME: course-admin
      KC_BOOTSTRAP_ADMIN_PASSWORD: course-admin-dev-only
    ports: ["127.0.0.1:18443:8443"]
    volumes:
      - ./configs/dev.crt:/opt/keycloak/conf/dev.crt:ro
      - ./configs/dev.key:/opt/keycloak/conf/dev.key:ro
      - ./configs/course-realm.json:/opt/keycloak/data/import/course-realm.json:ro
```

#### `configs/course-realm.json`

```json
{
  "realm": "course", "enabled": true,
  "roles": {"realm": [{"name": "reader"}, {"name": "operator"}]},
  "users": [{
    "username": "learner", "enabled": true,
    "email": "learner@example.test", "emailVerified": true,
    "firstName": "Course", "lastName": "Learner",
    "attributes": {"tenant_id": ["tenant-a"]},
    "realmRoles": ["reader"],
    "credentials": [{"type": "password", "value": "course-user-dev-only", "temporary": false}]
  }],
  "clients": [{
    "clientId": "course-web", "enabled": true,
    "protocol": "openid-connect", "publicClient": true,
    "standardFlowEnabled": true, "directAccessGrantsEnabled": false,
    "redirectUris": ["https://localhost:18444/auth/callback"],
    "webOrigins": ["https://localhost:18445"],
    "attributes": {"pkce.code.challenge.method": "S256"},
    "protocolMappers": [{
      "name": "tenant", "protocol": "openid-connect", "protocolMapper": "oidc-usermodel-attribute-mapper",
      "config": {"user.attribute": "tenant_id", "claim.name": "tenant_id", "jsonType.label": "String", "id.token.claim": "true", "access.token.claim": "true", "userinfo.token.claim": "true"}
    }, {
      "name": "roles", "protocol": "openid-connect", "protocolMapper": "oidc-usermodel-realm-role-mapper",
      "config": {"claim.name": "roles", "multivalued": "true", "jsonType.label": "String", "id.token.claim": "true", "access.token.claim": "true"}
    }]
  }]
}
```

#### `configs/envoy.yaml`

```yaml
node: {id: course-envoy, cluster: course}
admin:
  address: {socket_address: {address: 127.0.0.1, port_value: 19000}}
dynamic_resources:
  ads_config:
    api_type: GRPC
    transport_api_version: V3
    grpc_services: [{envoy_grpc: {cluster_name: xds_control}}]
  cds_config: {ads: {}, resource_api_version: V3}
  lds_config: {ads: {}, resource_api_version: V3}
static_resources:
  clusters:
  - name: xds_control
    type: STATIC
    connect_timeout: 2s
    typed_extension_protocol_options:
      envoy.extensions.upstreams.http.v3.HttpProtocolOptions:
        '@type': type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions
        explicit_http_config: {http2_protocol_options: {}}
    load_assignment:
      cluster_name: xds_control
      endpoints:
      - lb_endpoints:
        - endpoint:
            address: {socket_address: {address: 127.0.0.1, port_value: 18000}}
```

#### `database.go`

```go
// Package database is a real PostgreSQL lab. Use only a disposable course DSN.
package lab

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io/fs"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("COURSE_DATABASE_DSN required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database ping: %w", err)
	}
	return db, nil
}
func Provider(db *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, db, sub)
}
func Migrate(ctx context.Context, db *sql.DB) error {
	p, err := Provider(db)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

type Device struct {
	TenantID string `gorm:"column:tenant_id;primaryKey"`
	ID       int64  `gorm:"column:id;primaryKey"`
	Name     string `gorm:"column:name"`
}

func (Device) TableName() string { return "course_devices" }

type DeviceNote struct {
	ID   int64
	Name string
	Note sql.NullString
}

func List(ctx context.Context, db *sql.DB, tenant string, after int64, limit int) ([]Device, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid query")
	}
	rows, err := db.QueryContext(ctx, `SELECT tenant_id,id,name FROM course_devices WHERE tenant_id=$1 AND id>$2 ORDER BY id LIMIT $3`, tenant, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Device, 0)
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.TenantID, &d.ID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
func Joined(ctx context.Context, db *sql.DB, tenant string) ([]DeviceNote, error) {
	if strings.TrimSpace(tenant) == "" {
		return nil, errors.New("tenant required")
	}
	rows, err := db.QueryContext(ctx, `SELECT d.id,d.name,n.note FROM course_devices d LEFT JOIN course_device_notes n ON n.tenant_id=d.tenant_id AND n.device_id=d.id WHERE d.tenant_id=$1 ORDER BY d.id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DeviceNote, 0)
	for rows.Next() {
		var row DeviceNote
		if err := rows.Scan(&row.ID, &row.Name, &row.Note); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type Repository struct{ db *gorm.DB }

func NewRepository(db *sql.DB) (*Repository, error) {
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	return &Repository{g}, nil
}
func (r *Repository) Get(ctx context.Context, tenant string, id int64) (*Device, error) {
	if strings.TrimSpace(tenant) == "" || id < 1 {
		return nil, errors.New("invalid lookup")
	}
	var d Device
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, id).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}
	return &d, nil
}

var ErrConflict = errors.New("write conflict")

type Write struct {
	Tenant, Key, Payload string
	Expected             int64
}
type Result struct {
	Version int64
	Payload string
}

// Apply commits state, replay result, and outbox intent in ONE SQL transaction.
// Tenant-scoped transaction advisory lock serializes even the first write.
// Hash collisions serialize unrelated tenants; predicates still isolate their data.
func Apply(ctx context.Context, db *sql.DB, w Write) (Result, error) {
	if strings.TrimSpace(w.Tenant) == "" || strings.TrimSpace(w.Key) == "" || w.Expected < 0 {
		return Result{}, errors.New("invalid write")
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", w.Expected, w.Payload)))
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, w.Tenant); err != nil {
		return Result{}, err
	}
	var oldFingerprint []byte
	var result Result
	err = tx.QueryRowContext(ctx, `SELECT fingerprint,result_version,result_payload FROM course_idempotency WHERE tenant_id=$1 AND operation_key=$2`, w.Tenant, w.Key).Scan(&oldFingerprint, &result.Version, &result.Payload)
	if err == nil {
		if !bytes.Equal(oldFingerprint, fingerprint[:]) {
			return Result{}, ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return Result{}, err
		}
		return result, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_state(tenant_id) VALUES($1) ON CONFLICT DO NOTHING`, w.Tenant); err != nil {
		return Result{}, err
	}
	err = tx.QueryRowContext(ctx, `UPDATE course_state SET version=version+1,payload=$3 WHERE tenant_id=$1 AND version=$2 RETURNING version,payload`, w.Tenant, w.Expected, w.Payload).Scan(&result.Version, &result.Payload)
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrConflict
	}
	if err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_idempotency(tenant_id,operation_key,fingerprint,result_version,result_payload) VALUES($1,$2,$3,$4,$5)`, w.Tenant, w.Key, fingerprint[:], result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_outbox(tenant_id,version,payload) VALUES($1,$2,$3)`, w.Tenant, result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if err = tx.Commit(); err != nil {
		return Result{}, err
	}
	return result, nil
}
```

#### `foundation_test.go`

```go
package lab

import (
	"context"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	bridge "example.com/learn/transport-foundation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestVerifiedSessionToFoundationHTTPAndCache(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/devices/1" {
			t.Error(r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"1","name":"verified-router","online":false}`))
	}))
	defer provider.Close()
	ao, e := gateway.NewHTTPProvider(provider.URL, provider.Client(), "ao")
	if e != nil {
		t.Fatal(e)
	}
	svc, e := gateway.NewService(context.Background(), map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: ao}}, gateway.Config{TTL: time.Minute, FetchTimeout: time.Second, MaxEntries: 8})
	if e != nil {
		t.Fatal(e)
	}
	defer svc.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	app := &App{Sessions: fixture(t)}
	sid, e := app.Sessions.Create(ctx, Session{Subject: "u", Tenant: "tenant-a", Roles: []string{"reader"}, ExpiresAt: time.Now().Add(time.Hour)})
	if e != nil {
		t.Fatal(e)
	}
	h := make(http.Header)
	h.Set("Cookie", CookieName+"="+sid)
	h.Set("X-Tenant-ID", "tenant-b")
	who, e := app.Resolve(ctx, h)
	if e != nil {
		t.Fatal(e)
	}
	secret := "01234567890123456789012345678901"
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(TrustedUnary(secret), transport.TenantFromTrustedMetadata))
	pb.RegisterDeviceServiceServer(server, transport.DeviceServer{Lookup: bridge.Lookup(svc)})
	go server.Serve(listener)
	defer server.Stop()
	conn, e := grpc.NewClient("passthrough:///foundation", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	client := pb.NewDeviceServiceClient(conn)
	for i := 0; i < 2; i++ {
		result, e := client.GetDevice(Forward(ctx, who, secret), &pb.GetDeviceRequest{DeviceId: "1"})
		if e != nil || result.TenantId != "tenant-a" || result.DisplayName != "verified-router" || result.Online == nil || *result.Online {
			t.Fatal(result, e)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("foundation cache not retained", calls.Load())
	}
	if e = app.Sessions.Logout(ctx, sid); e != nil {
		t.Fatal(e)
	}
	if _, e = app.Resolve(ctx, h); e == nil {
		t.Fatal("revoked session must not produce forwarding principal")
	}
}
```

#### `jwt.go`

```go
package lab

import (
	"context"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
)

// Only a configured issuer/JWKS URL may construct this verifier. Never use a token's jku.
type Principal struct {
	Subject string   `json:"sub"`
	Tenant  string   `json:"tenant_id"`
	Roles   []string `json:"roles"`
}
type Authenticator struct{ v *oidc.IDTokenVerifier }

func NewAuthenticator(ctx context.Context, issuer, audience, jwks string) *Authenticator {
	return &Authenticator{oidc.NewVerifier(issuer, oidc.NewRemoteKeySet(ctx, jwks), &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{"RS256"}})}
}
func (a *Authenticator) Verify(ctx context.Context, raw string) (Principal, error) {
	token, err := a.v.Verify(ctx, raw)
	if err != nil {
		return Principal{}, err
	}
	var p Principal
	if err = token.Claims(&p); err != nil {
		return Principal{}, err
	}
	if p.Subject == "" || p.Tenant == "" {
		return Principal{}, errors.New("subject and tenant required")
	}
	return p, nil
}
```

#### `jwt_test.go`

```go
package lab

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Fresh local keys are test fixtures, unrelated to any live Keycloak realm.
func TestRealJWTVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	public := jose.JSONWebKey{Key: &key.PublicKey, KeyID: "fixture", Algorithm: "RS256", Use: "sig"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{public}})
	}))
	defer srv.Close()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "fixture"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := NewAuthenticator(context.Background(), "https://issuer.test", "maestro-api", srv.URL)
	mint := func(issuer, aud string, expiry time.Time, tenant string) string {
		raw, e := jwt.Signed(signer).Claims(jwt.Claims{Issuer: issuer, Subject: "user-a", Audience: jwt.Audience{aud}, Expiry: jwt.NewNumericDate(expiry)}).Claims(map[string]any{"tenant_id": tenant, "roles": []string{"reader"}}).Serialize()
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	good := mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "tenant-a")
	p, e := a.Verify(context.Background(), good)
	if e != nil || p.Subject != "user-a" || p.Tenant != "tenant-a" {
		t.Fatal(p, e)
	}
	router := RealmRouter{"https://issuer.test": Realm{Tenant: "tenant-a", Authenticator: a}}
	if _, e := router.Verify(context.Background(), "https://issuer.test", good); e != nil {
		t.Fatal(e)
	}
	if _, e := router.Verify(context.Background(), "https://unlisted.test", good); e == nil {
		t.Fatal("unlisted realm")
	}
	cross := mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "tenant-b")
	if _, e := router.Verify(context.Background(), "https://issuer.test", cross); e == nil {
		t.Fatal("realm asserted another tenant")
	}
	for _, raw := range []string{mint("https://evil.test", "maestro-api", time.Now().Add(time.Hour), "tenant-a"), mint("https://issuer.test", "other", time.Now().Add(time.Hour), "tenant-a"), mint("https://issuer.test", "maestro-api", time.Now().Add(-time.Hour), "tenant-a"), mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "")} {
		if _, e = a.Verify(context.Background(), raw); e == nil {
			t.Fatal("invalid token accepted")
		}
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	badSigner, _ := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: other}, nil)
	bad, _ := jwt.Signed(badSigner).Claims(jwt.Claims{Issuer: "https://issuer.test", Subject: "u", Audience: jwt.Audience{"maestro-api"}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour))}).Serialize()
	if _, e = a.Verify(context.Background(), bad); e == nil {
		t.Fatal("signature accepted")
	}
}
```

#### `migrations/00001_schema.sql`

```sql
-- +goose Up
CREATE TABLE course_tenants (tenant_id text PRIMARY KEY, display_name text NOT NULL);
CREATE TABLE course_devices (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), id bigint NOT NULL,
 name text NOT NULL, PRIMARY KEY (tenant_id, id)
);
-- The primary-key B-tree supports tenant equality + id range/order.
CREATE TABLE course_device_notes (
 tenant_id text NOT NULL, device_id bigint NOT NULL, note text NOT NULL,
 PRIMARY KEY (tenant_id, device_id),
 FOREIGN KEY (tenant_id, device_id) REFERENCES course_devices(tenant_id, id)
);
CREATE TABLE course_state (
 tenant_id text PRIMARY KEY REFERENCES course_tenants(tenant_id),
 version bigint NOT NULL DEFAULT 0 CHECK (version >= 0), payload text NOT NULL DEFAULT ''
);
CREATE TABLE course_idempotency (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), operation_key text NOT NULL,
 fingerprint bytea NOT NULL, result_version bigint NOT NULL, result_payload text NOT NULL,
 PRIMARY KEY (tenant_id, operation_key)
);
CREATE TABLE course_outbox (
 event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), version bigint NOT NULL,
 payload text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), sent_at timestamptz,
 UNIQUE (tenant_id, version)
);
CREATE INDEX course_outbox_pending ON course_outbox(event_id) WHERE sent_at IS NULL;
-- +goose Down
DROP TABLE course_outbox;
DROP TABLE course_idempotency;
DROP TABLE course_state;
DROP TABLE course_device_notes;
DROP TABLE course_devices;
DROP TABLE course_tenants;
```

#### `migrations/00002_expand_display_name.sql`

```sql
-- +goose Up
-- Expand only: nullable, so old readers/writers remain compatible.
ALTER TABLE course_devices ADD COLUMN display_label text;
-- +goose Down
ALTER TABLE course_devices DROP COLUMN display_label;
```

#### `oidc.go`

```go
package lab

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OIDCInputs are server configuration, never arbitrary callback query parameters.
type OIDCInputs struct{ Issuer, ClientID, ClientSecret, RedirectURL string }

type OIDCBoundary struct {
	Config   oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

// NewOIDCBoundary performs provider discovery using the official library.
// This constructor contacts the configured issuer; tests do not run live discovery.
func NewOIDCBoundary(ctx context.Context, in OIDCInputs) (*OIDCBoundary, error) {
	for _, raw := range []string{in.Issuer, in.RedirectURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
			return nil, errors.New("HTTPS issuer and registered callback required")
		}
	}
	if in.ClientID == "" {
		return nil, errors.New("client ID required")
	}
	provider, err := oidc.NewProvider(ctx, in.Issuer)
	if err != nil {
		return nil, errors.New("provider discovery failed")
	}
	return &OIDCBoundary{
		Config:   oauth2.Config{ClientID: in.ClientID, ClientSecret: in.ClientSecret, RedirectURL: in.RedirectURL, Endpoint: provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile"}},
		Verifier: provider.Verifier(&oidc.Config{ClientID: in.ClientID}),
	}, nil
}

// LoginURL requires cryptographically random state/nonce and oauth2.GenerateVerifier().
// Caller persists a TTL-bounded, one-use record bound to this browser before redirect.
func (b *OIDCBoundary) LoginURL(state, nonce, pkceVerifier string) (string, error) {
	if state == "" || nonce == "" || len(pkceVerifier) < 43 || len(pkceVerifier) > 128 {
		return "", errors.New("valid login attempt required")
	}
	return b.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(pkceVerifier), oidc.Nonce(nonce)), nil
}

// ExchangeVerified runs only after atomic, browser-bound state consumption.
// It never establishes a session or returns tokens until ID-token verification succeeds.
func (b *OIDCBoundary) ExchangeVerified(ctx context.Context, code, pkceVerifier, expectedNonce string) (*oauth2.Token, *oidc.IDToken, error) {
	if b.Verifier == nil || code == "" || pkceVerifier == "" || expectedNonce == "" {
		return nil, nil, errors.New("verified callback inputs required")
	}
	tokens, err := b.Config.Exchange(ctx, code, oauth2.VerifierOption(pkceVerifier))
	if err != nil {
		return nil, nil, errors.New("token exchange failed")
	}
	rawIDToken, ok := tokens.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, nil, errors.New("ID token required")
	}
	idToken, err := b.Verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, nil, errors.New("ID token verification failed")
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(expectedNonce)) != 1 {
		return nil, nil, errors.New("ID token nonce mismatch")
	}
	return tokens, idToken, nil
}
```

#### `realms.go`

```go
package lab

import (
	"context"
	"errors"
)

// The map is provisioned by operators. An unverified issuer hint can only select an existing verifier.
type Realm struct {
	Tenant        string
	Authenticator *Authenticator
}
type RealmRouter map[string]Realm

func (r RealmRouter) Verify(ctx context.Context, issuerHint, raw string) (Principal, error) {
	realm, ok := r[issuerHint]
	if !ok || realm.Authenticator == nil {
		return Principal{}, errors.New("issuer not allowed")
	}
	p, e := realm.Authenticator.Verify(ctx, raw)
	if e != nil {
		return Principal{}, e
	}
	if p.Tenant != realm.Tenant {
		return Principal{}, errors.New("issuer cannot assert this tenant")
	}
	return p, nil
}
```

#### `refresh.go`

```go
package lab

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
)

var ErrBusy = errors.New("refresh in progress")
var ErrRevoked = errors.New("session revoked or refresh lease lost")
var finish = redis.NewScript(`
if redis.call('GET',KEYS[2]) ~= ARGV[1] then return 0 end
if redis.call('GET',KEYS[1]) ~= ARGV[2] then return 0 end
local ttl=redis.call('PTTL',KEYS[1]); if ttl <= 0 then return 0 end
redis.call('SET',KEYS[1],ARGV[3],'PX',ttl)
return 1`)
var unlock = redis.NewScript(`if redis.call('GET',KEYS[1]) == ARGV[1] then return redis.call('DEL',KEYS[1]) end return 0`)

// No automatic retry of a rotating refresh token after an uncertain network response.
func (s *Store) Refresh(ctx context.Context, id string, exchange func(context.Context, Session) (Session, error)) (Session, error) {
	owner, e := NewID()
	if e != nil {
		return Session{}, e
	}
	lock := "refresh:" + id
	ok, e := s.R.SetNX(ctx, lock, owner, 10*time.Second).Result()
	if e != nil {
		return Session{}, e
	}
	if !ok {
		return Session{}, ErrBusy
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = unlock.Run(cleanup, s.R, []string{lock}, owner).Err()
	}()
	raw, e := s.R.Get(ctx, "session:"+id).Bytes()
	if e != nil {
		return Session{}, e
	}
	old, e := s.decode(id, raw)
	if e != nil {
		return Session{}, e
	}
	if !time.Now().Before(old.ExpiresAt) {
		return Session{}, ErrRevoked
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	next, e := exchange(bounded, old)
	if e != nil {
		_ = s.Logout(ctx, id)
		return Session{}, e
	}
	// Refresh cannot move the principal or extend the absolute session lifetime.
	if next.Subject != old.Subject || next.Tenant != old.Tenant {
		return Session{}, ErrRevoked
	}
	next.ExpiresAt = old.ExpiresAt
	encoded, e := s.encode(id, next)
	if e != nil {
		return Session{}, e
	}
	n, e := finish.Run(ctx, s.R, []string{"session:" + id, lock}, owner, raw, encoded).Int()
	if e != nil {
		return Session{}, e
	}
	if n != 1 {
		return Session{}, ErrRevoked
	}
	return next, nil
}
```

#### `secure_snapshot.go`

```go
package lab

import (
	transport "example.com/learn/maestro-transport/transport"
	cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	ext "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/ext_authz/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	tls "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	cachetypes "github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"time"
)

func pack(m proto.Message) *anypb.Any {
	a, e := anypb.New(m)
	if e != nil {
		panic(e)
	}
	return a
}

// Clone the earlier snapshot, replace its fixture Lua boundary, retain transcoder and tenant routes.
func SecureSnapshot(version string, s transport.Service, cert, key, authzHost string, authzPort uint32) (*cache.Snapshot, error) {
	old, e := transport.BuildSnapshot(version, s)
	if e != nil {
		return nil, e
	}
	resources := map[resource.Type][]cachetypes.Resource{}
	for _, c := range old.GetResources(resource.ClusterType) {
		resources[resource.ClusterType] = append(resources[resource.ClusterType], proto.Clone(c.(proto.Message)))
	}
	authCluster := &cluster.Cluster{Name: "identity-authz", ConnectTimeout: durationpb.New(time.Second), ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_STATIC}, Http2ProtocolOptions: &core.Http2ProtocolOptions{}, LoadAssignment: &endpoint.ClusterLoadAssignment{ClusterName: "identity-authz", Endpoints: []*endpoint.LocalityLbEndpoints{{LbEndpoints: []*endpoint.LbEndpoint{{HostIdentifier: &endpoint.LbEndpoint_Endpoint{Endpoint: &endpoint.Endpoint{Address: &core.Address{Address: &core.Address_SocketAddress{SocketAddress: &core.SocketAddress{Address: authzHost, PortSpecifier: &core.SocketAddress_PortValue{PortValue: authzPort}}}}}}}}}}}}
	resources[resource.ClusterType] = append(resources[resource.ClusterType], authCluster)
	config := &ext.ExtAuthz{TransportApiVersion: core.ApiVersion_V3, Services: &ext.ExtAuthz_GrpcService{GrpcService: &core.GrpcService{TargetSpecifier: &core.GrpcService_EnvoyGrpc_{EnvoyGrpc: &core.GrpcService_EnvoyGrpc{ClusterName: "identity-authz"}}, Timeout: durationpb.New(2 * time.Second)}}, FailureModeAllow: false, ClearRouteCache: true}
	for _, r := range old.GetResources(resource.ListenerType) {
		l := proto.Clone(r.(*listener.Listener)).(*listener.Listener)
		l.Address.GetSocketAddress().PortSpecifier = &core.SocketAddress_PortValue{PortValue: 18445}
		for _, chain := range l.FilterChains {
			chain.TransportSocket = &core.TransportSocket{Name: "envoy.transport_sockets.tls", ConfigType: &core.TransportSocket_TypedConfig{TypedConfig: pack(&tls.DownstreamTlsContext{CommonTlsContext: &tls.CommonTlsContext{TlsCertificates: []*tls.TlsCertificate{{CertificateChain: &core.DataSource{Specifier: &core.DataSource_Filename{Filename: cert}}, PrivateKey: &core.DataSource{Specifier: &core.DataSource_Filename{Filename: key}}}}}})}}
			for _, filter := range chain.Filters {
				manager := new(hcm.HttpConnectionManager)
				if e = filter.GetTypedConfig().UnmarshalTo(manager); e != nil {
					return nil, e
				}
				newFilters := []*hcm.HttpFilter{{Name: "envoy.filters.http.ext_authz", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: pack(config)}}}
				for _, f := range manager.HttpFilters {
					if f.Name != "envoy.filters.http.lua" {
						newFilters = append(newFilters, f)
					}
				}
				manager.HttpFilters = newFilters
				filter.ConfigType = &listener.Filter_TypedConfig{TypedConfig: pack(manager)}
				if e = manager.ValidateAll(); e != nil {
					return nil, e
				}
			}
		}
		if e = l.ValidateAll(); e != nil {
			return nil, e
		}
		resources[resource.ListenerType] = append(resources[resource.ListenerType], l)
	}
	if e = authCluster.ValidateAll(); e != nil {
		return nil, e
	}
	if e = config.ValidateAll(); e != nil {
		return nil, e
	}
	snapshot, e := cache.NewSnapshot(version, resources)
	if e != nil {
		return nil, e
	}
	return snapshot, snapshot.Consistent()
}
```

#### `session.go`

```go
package lab

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"io"
	"net/http"
	"time"
)

type Session struct {
	Subject, Tenant, RefreshToken, CSRF string
	Roles                               []string
	ExpiresAt                           time.Time
}
type Store struct {
	R    *redis.Client
	AEAD cipher.AEAD
}

func NewStore(r *redis.Client, key []byte) (*Store, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		return nil, e
	}
	return &Store{r, a}, nil
}
func NewID() (string, error) {
	b := make([]byte, 32)
	_, e := io.ReadFull(rand.Reader, b)
	return base64.RawURLEncoding.EncodeToString(b), e
}
func (s *Store) encode(id string, v Session) ([]byte, error) {
	p, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	n := make([]byte, s.AEAD.NonceSize())
	if _, e = io.ReadFull(rand.Reader, n); e != nil {
		return nil, e
	}
	return s.AEAD.Seal(n, n, p, []byte(id)), nil
}
func (s *Store) decode(id string, b []byte) (Session, error) {
	var v Session
	n := s.AEAD.NonceSize()
	if len(b) < n {
		return v, errors.New("invalid ciphertext")
	}
	p, e := s.AEAD.Open(nil, b[:n], b[n:], []byte(id))
	if e != nil {
		return v, e
	}
	e = json.Unmarshal(p, &v)
	return v, e
}
func (s *Store) Create(ctx context.Context, v Session) (string, error) {
	if v.Subject == "" || v.Tenant == "" || !time.Now().Before(v.ExpiresAt) {
		return "", errors.New("invalid session")
	}
	id, e := NewID()
	if e != nil {
		return "", e
	}
	b, e := s.encode(id, v)
	if e != nil {
		return "", e
	}
	ok, e := s.R.SetNX(ctx, "session:"+id, b, time.Until(v.ExpiresAt)).Result()
	if e != nil {
		return "", e
	}
	if !ok {
		return "", errors.New("ID collision")
	}
	return id, nil
}
func (s *Store) Get(ctx context.Context, id string) (Session, error) {
	b, e := s.R.Get(ctx, "session:"+id).Bytes()
	if e != nil {
		return Session{}, e
	}
	v, e := s.decode(id, b)
	if e != nil {
		return Session{}, e
	}
	if !time.Now().Before(v.ExpiresAt) {
		return Session{}, errors.New("expired session")
	}
	return v, nil
}
func (s *Store) Logout(ctx context.Context, id string) error {
	return s.R.Del(ctx, "session:"+id).Err()
}

const CookieName = "__Host-Http-course-session"

func SetCookie(w http.ResponseWriter, id string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires})
}
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
}
```

#### `snapshot_test.go`

```go
package lab

import (
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"testing"
)

func TestSecureSnapshotReplacesFixture(t *testing.T) {
	set := new(descriptorpb.FileDescriptorSet)
	seen := map[string]bool{}
	var visit func(protoreflect.FileDescriptor)
	visit = func(fd protoreflect.FileDescriptor) {
		if seen[fd.Path()] {
			return
		}
		seen[fd.Path()] = true
		imports := fd.Imports()
		for i := 0; i < imports.Len(); i++ {
			visit(imports.Get(i).FileDescriptor)
		}
		set.File = append(set.File, protodesc.ToFileDescriptorProto(fd))
	}
	visit(pb.File_course_proto)
	raw, e := proto.Marshal(set)
	if e != nil {
		t.Fatal(e)
	}
	snapshot, e := SecureSnapshot("test", transport.Service{Name: "core", Host: "127.0.0.1", Port: 19090, ProtoService: "course.v1.DeviceService", Descriptor: raw}, "configs/dev.crt", "configs/dev.key", "127.0.0.1", 19091)
	if e != nil {
		t.Fatal(e)
	}
	if len(snapshot.GetResources(resource.ClusterType)) != 2 {
		t.Fatal("authz cluster missing")
	}
	for _, r := range snapshot.GetResources(resource.ListenerType) {
		l := r.(*listener.Listener)
		if l.Address.GetSocketAddress().GetPortValue() != 18445 {
			t.Fatal("TLS listener port")
		}
		for _, chain := range l.FilterChains {
			if chain.TransportSocket == nil {
				t.Fatal("TLS missing")
			}
			m := new(hcm.HttpConnectionManager)
			if e = chain.Filters[0].GetTypedConfig().UnmarshalTo(m); e != nil {
				t.Fatal(e)
			}
			if m.HttpFilters[0].Name != "envoy.filters.http.ext_authz" {
				t.Fatal("authz must precede transcoder")
			}
			for _, f := range m.HttpFilters {
				if f.Name == "envoy.filters.http.lua" {
					t.Fatal("fixture identity survived")
				}
			}
		}
	}
}
```

#### `solution.go`

```go
package lab

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"golang.org/x/oauth2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"net/http"
	"strconv"
	"time"
)

type App struct {
	Sessions       *Store
	OIDC           *OIDCBoundary
	DB             *sql.DB
	Repo           *Repository
	Origin         string
	Tenant         string
	BoundarySecret string
}

func Assemble(ctx context.Context, db *sql.DB, store *Store, oidc *OIDCBoundary, origin, tenant string) (*App, error) {
	if origin == "" || tenant == "" {
		return nil, errors.New("configured origin and tenant required")
	}
	if e := Migrate(ctx, db); e != nil {
		return nil, e
	}
	r, e := NewRepository(db)
	if e != nil {
		return nil, e
	}
	return &App{Sessions: store, OIDC: oidc, DB: db, Repo: r, Origin: origin, Tenant: tenant}, nil
}
func (a *App) ProvisionTenant(ctx context.Context) error {
	_, e := a.DB.ExecContext(ctx, `INSERT INTO course_tenants(tenant_id,display_name) VALUES($1,$1) ON CONFLICT DO NOTHING`, a.Tenant)
	return e
}
func (a *App) Resolve(ctx context.Context, h http.Header) (Principal, error) {
	r := &http.Request{Header: h}
	c, e := r.Cookie(CookieName)
	if e != nil {
		return Principal{}, e
	}
	s, e := a.Sessions.Get(ctx, c.Value)
	if e != nil {
		return Principal{}, e
	}
	return Principal{Subject: s.Subject, Tenant: s.Tenant, Roles: s.Roles}, nil
}
func (a *App) Authorizer() *Authorizer {
	return &Authorizer{Policy: Policy{Fresh: true}, BoundarySecret: a.BoundarySecret, Resolve: a.Resolve, Lookup: func(ctx context.Context, p Principal, raw string) (Resource, error) {
		id, e := strconv.ParseInt(raw, 10, 64)
		if e != nil {
			return Resource{}, e
		}
		d, e := a.Repo.Get(ctx, p.Tenant, id)
		if e != nil {
			return Resource{}, e
		}
		if d == nil {
			return Resource{}, errors.New("device absent")
		}
		return Resource{ID: raw, Tenant: d.TenantID}, nil
	}}
}

// Forward replaces caller metadata. Pass only a Principal obtained from Resolve/verified tokens.
func Forward(ctx context.Context, p Principal, secret string) context.Context {
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", p.Tenant, "x-user-id", p.Subject, "x-user-roles", joinRoles(p.Roles), "x-course-boundary-token", secret))
}
func joinRoles(roles []string) string {
	var out string
	for i, r := range roles {
		if i > 0 {
			out += ","
		}
		out += r
	}
	return out
}

// This interceptor supplements network isolation; secret is configured server-side, never browser input.
func TrustedUnary(secret string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		v := md.Get("x-course-boundary-token")
		if len(secret) < 32 || len(v) != 1 || subtle.ConstantTimeCompare([]byte(v[0]), []byte(secret)) != 1 || len(md.Get("x-tenant-id")) != 1 || len(md.Get("x-user-id")) != 1 {
			return nil, status.Error(codes.Unauthenticated, "trusted gateway required")
		}
		return next(ctx, req)
	}
}

type Pending struct {
	Browser, Nonce, Verifier string
	Expires                  time.Time
}

const BrowserCookie = "__Host-course-login"

func (a *App) newPending(ctx context.Context, browser string) (string, Pending, error) {
	state, e := NewID()
	if e != nil {
		return "", Pending{}, e
	}
	nonce, e := NewID()
	if e != nil {
		return "", Pending{}, e
	}
	p := Pending{browser, nonce, oauth2.GenerateVerifier(), time.Now().Add(5 * time.Minute)}
	raw, e := json.Marshal(p)
	if e != nil {
		return "", Pending{}, e
	}
	n := make([]byte, a.Sessions.AEAD.NonceSize())
	if _, e = rand.Read(n); e != nil {
		return "", Pending{}, e
	}
	encrypted := a.Sessions.AEAD.Seal(n, n, raw, []byte("login:"+state))
	e = a.Sessions.R.Set(ctx, "login:"+state, encrypted, 5*time.Minute).Err()
	return state, p, e
}
func (a *App) consumePending(ctx context.Context, state, browser string) (Pending, error) {
	var p Pending
	if state == "" || browser == "" {
		return p, errors.New("browser and state required")
	}
	key := "login:" + state
	raw, e := a.Sessions.R.Get(ctx, key).Bytes()
	if e != nil {
		return p, e
	}
	n := a.Sessions.AEAD.NonceSize()
	if len(raw) < n {
		return p, errors.New("bad pending record")
	}
	plain, e := a.Sessions.AEAD.Open(nil, raw[:n], raw[n:], []byte(key))
	if e != nil {
		return p, e
	}
	if e = json.Unmarshal(plain, &p); e != nil {
		return p, e
	}
	if subtle.ConstantTimeCompare([]byte(p.Browser), []byte(browser)) != 1 || !time.Now().Before(p.Expires) {
		return p, errors.New("bad browser binding")
	}
	count, e := a.Sessions.R.Eval(ctx, `if redis.call('GET',KEYS[1]) == ARGV[1] then return redis.call('DEL',KEYS[1]) end return 0`, []string{key}, raw).Int()
	if e != nil {
		return p, e
	}
	if count != 1 {
		return p, errors.New("callback replay")
	}
	return p, nil
}
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/login", func(w http.ResponseWriter, r *http.Request) {
		if a.OIDC == nil {
			http.Error(w, "OIDC unavailable", 503)
			return
		}
		browser, e := NewID()
		if e != nil {
			http.Error(w, "random source unavailable", 503)
			return
		}
		state, p, e := a.newPending(r.Context(), browser)
		if e != nil {
			http.Error(w, "login store unavailable", 503)
			return
		}
		target, e := a.OIDC.LoginURL(state, p.Nonce, p.Verifier)
		if e != nil {
			http.Error(w, "login failed", 503)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: BrowserCookie, Value: browser, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 300})
		http.Redirect(w, r, target, http.StatusFound)
	})
	mux.HandleFunc("GET /auth/callback", func(w http.ResponseWriter, r *http.Request) {
		if a.OIDC == nil {
			http.Error(w, "OIDC unavailable", 503)
			return
		}
		browser, e := r.Cookie(BrowserCookie)
		if e != nil {
			http.Error(w, "login cookie required", 401)
			return
		}
		p, e := a.consumePending(r.Context(), r.URL.Query().Get("state"), browser.Value)
		if e != nil {
			http.Error(w, "invalid callback", 401)
			return
		}
		tokens, id, e := a.OIDC.ExchangeVerified(r.Context(), r.URL.Query().Get("code"), p.Verifier, p.Nonce)
		if e != nil {
			http.Error(w, "invalid identity", 401)
			return
		}
		var who Principal
		if e = id.Claims(&who); e != nil || who.Subject == "" || who.Tenant != a.Tenant {
			http.Error(w, "tenant forbidden", 403)
			return
		}
		var tenant string
		if e = a.DB.QueryRowContext(r.Context(), `SELECT tenant_id FROM course_tenants WHERE tenant_id=$1`, who.Tenant).Scan(&tenant); e != nil {
			http.Error(w, "tenant not provisioned", 403)
			return
		}
		csrf, e := NewID()
		if e != nil {
			http.Error(w, "random source unavailable", 503)
			return
		}
		expires := time.Now().Add(8 * time.Hour)
		sid, e := a.Sessions.Create(r.Context(), Session{Subject: who.Subject, Tenant: who.Tenant, Roles: who.Roles, RefreshToken: tokens.RefreshToken, CSRF: csrf, ExpiresAt: expires})
		if e != nil {
			http.Error(w, "session unavailable", 503)
			return
		}
		SetCookie(w, sid, expires)
		http.SetCookie(w, &http.Cookie{Name: BrowserCookie, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /auth/session", func(w http.ResponseWriter, r *http.Request) {
		c, e := r.Cookie(CookieName)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		s, e := a.Sessions.Get(r.Context(), c.Value)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(struct {
			CSRF string `json:"csrf"`
		}{s.CSRF})
	})
	mux.HandleFunc("POST /auth/logout", func(w http.ResponseWriter, r *http.Request) {
		c, e := r.Cookie(CookieName)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		s, e := a.Sessions.Get(r.Context(), c.Value)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		if r.Header.Get("Origin") != a.Origin || s.CSRF == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(s.CSRF)) != 1 {
			http.Error(w, "CSRF rejected", 403)
			return
		}
		if e = a.Sessions.Logout(r.Context(), c.Value); e != nil {
			http.Error(w, "logout unavailable", 503)
			return
		}
		ClearCookie(w)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		if a.OIDC == nil {
			http.Error(w, "OIDC unavailable", 503)
			return
		}
		c, e := r.Cookie(CookieName)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		old, e := a.Sessions.Get(r.Context(), c.Value)
		if e != nil {
			http.Error(w, "unauthenticated", 401)
			return
		}
		if r.Header.Get("Origin") != a.Origin || old.CSRF == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(old.CSRF)) != 1 {
			http.Error(w, "CSRF rejected", 403)
			return
		}
		_, e = a.Sessions.Refresh(r.Context(), c.Value, func(ctx context.Context, old Session) (Session, error) {
			if old.RefreshToken == "" {
				return Session{}, errors.New("no refresh credential")
			}
			token, e := a.OIDC.Config.TokenSource(ctx, &oauth2.Token{RefreshToken: old.RefreshToken, Expiry: time.Now().Add(-time.Hour)}).Token()
			if e != nil {
				return Session{}, e
			}
			if raw, ok := token.Extra("id_token").(string); ok {
				verified, e := a.OIDC.Verifier.Verify(ctx, raw)
				if e != nil {
					return Session{}, e
				}
				var p Principal
				if e = verified.Claims(&p); e != nil {
					return Session{}, e
				}
				if p.Subject != old.Subject || p.Tenant != old.Tenant {
					return Session{}, errors.New("refreshed principal moved")
				}
				old.Roles = p.Roles
			}
			if token.RefreshToken != "" {
				old.RefreshToken = token.RefreshToken
			}
			return old, nil
		})
		if errors.Is(e, ErrBusy) {
			http.Error(w, "retry after refresh completes", 409)
			return
		}
		if e != nil {
			http.Error(w, "refresh rejected", 401)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func fixture(t *testing.T) *Store {
	t.Helper()
	m := miniredis.RunT(t)
	r := redis.NewClient(&redis.Options{Addr: m.Addr()})
	t.Cleanup(func() { r.Close() })
	s, e := NewStore(r, []byte("01234567890123456789012345678901"))
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestSessionTrustedGRPCAndLogout(t *testing.T) {
	s := fixture(t)
	ctx := context.Background()
	secret := "01234567890123456789012345678901"
	a := &App{Sessions: s, Origin: "https://gateway.test"}
	sid, e := s.Create(ctx, Session{Subject: "u", Tenant: "tenant-a", Roles: []string{"reader"}, CSRF: "fixture-csrf", ExpiresAt: time.Now().Add(time.Hour)})
	if e != nil {
		t.Fatal(e)
	}
	h := make(http.Header)
	h.Set("Cookie", CookieName+"="+sid)
	h.Set("X-Tenant-ID", "forged")
	p, e := a.Resolve(ctx, h)
	if e != nil || p.Tenant != "tenant-a" {
		t.Fatal(p, e)
	}
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(TrustedUnary(secret), func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		if md.Get("x-tenant-id")[0] != "tenant-a" {
			t.Error("forged tenant forwarded")
		}
		return next(ctx, req)
	}))
	healthpb.RegisterHealthServer(server, health.NewServer())
	go server.Serve(listener)
	defer server.Stop()
	conn, e := grpc.NewClient("passthrough:///test", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	client := healthpb.NewHealthClient(conn)
	forged := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "forged"))
	if _, e = client.Check(forged, &healthpb.HealthCheckRequest{}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	if _, e = client.Check(Forward(forged, p, secret), &healthpb.HealthCheckRequest{}); e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "https://gateway.test/auth/logout", nil)
	r.Header = h.Clone()
	r.Header.Set("Origin", a.Origin)
	a.Routes().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	r.Header.Set("X-CSRF-Token", "fixture-csrf")
	a.Routes().ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
	if _, e = a.Resolve(ctx, h); e == nil {
		t.Fatal("revoked session accepted")
	}
}
func TestPendingAcrossReplicas(t *testing.T) {
	s := fixture(t)
	a := &App{Sessions: s}
	b := &App{Sessions: s}
	ctx := context.Background()
	state, _, e := a.newPending(ctx, "browser-a")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = b.consumePending(ctx, state, "browser-b"); e == nil {
		t.Fatal("binding")
	}
	if _, e = b.consumePending(ctx, state, "browser-a"); e != nil {
		t.Fatal(e)
	}
	if _, e = a.consumePending(ctx, state, "browser-a"); e == nil {
		t.Fatal("replay")
	}
}
func TestIdentityDataSQL(t *testing.T) {
	dsn := os.Getenv("COURSE_DATABASE_DSN")
	if dsn == "" {
		t.Skip("COURSE_DATABASE_DSN absent: assembled PostgreSQL flow not executed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, e := Open(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	tenant := "milestone-" + time.Now().Format("150405.000000000")
	a, e := Assemble(ctx, db, fixture(t), nil, "https://gateway.test", tenant)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.ProvisionTenant(ctx); e != nil {
		t.Fatal(e)
	}
	defer func() {
		db.ExecContext(context.Background(), `DELETE FROM course_devices WHERE tenant_id=$1`, tenant)
		db.ExecContext(context.Background(), `DELETE FROM course_tenants WHERE tenant_id=$1`, tenant)
	}()
	if _, e = db.ExecContext(ctx, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,1,'router')`, tenant); e != nil {
		t.Fatal(e)
	}
	sid, e := a.Sessions.Create(ctx, Session{Subject: "u", Tenant: tenant, Roles: []string{"reader"}, ExpiresAt: time.Now().Add(time.Hour)})
	if e != nil {
		t.Fatal(e)
	}
	req := request("GET", "/v1/devices/1")
	req.Attributes.Request.Http.Headers["cookie"] = CookieName + "=" + sid
	response, e := a.Authorizer().Check(ctx, req)
	if e != nil || response.Status.Code != 0 {
		t.Fatal(response, e)
	}
	req.Attributes.Request.Http.Method = "PATCH"
	response, _ = a.Authorizer().Check(ctx, req)
	if response.Status.Code == 0 {
		t.Fatal("reader write accepted")
	}
	if e = a.Sessions.Logout(ctx, sid); e != nil {
		t.Fatal(e)
	}
	req.Attributes.Request.Http.Method = "GET"
	response, _ = a.Authorizer().Check(ctx, req)
	if response.Status.Code == 0 {
		t.Fatal("revoked session accepted")
	}
}
```

### Chạy và đọc kết quả

```sh
go mod tidy
go test -race -v ./...
```

`go.sum` được Go tạo từ các dependency đã pin; giữ file đó cùng module của bạn. Không cần một phiên bản CLI Goose riêng vì code gọi provider API của Goose.

Test PostgreSQL chỉ thực thi SQL khi bạn chủ động đặt `COURSE_DATABASE_DSN` trỏ vào database lab dùng riêng. Không có DSN thì output phải có `SKIP`; kết quả đó chỉ xác nhận compile và các test không cần database.

Module này phụ thuộc sibling `../transport` đã extract từ buổi 024. `SecureSnapshot` và `cmd/gateway` dùng generated protobuf và API transport thật; xem [MILESTONE-IDENTITY-DATA.md](MILESTONE-IDENTITY-DATA.md) cho bố trí thư mục và runtime. Command startup yêu cầu PostgreSQL, Redis và certificate, còn test mặc định không tự khởi động chúng.

### Bằng chứng kiểm tra bản lời giải

Trong lần biên soạn, source trên được extract sang module tạm và chạy race-enabled Go tests. Go toolchain là 1.26.5; module khai báo baseline Go 1.25.7. Một số command/package có thể cần Go tối thiểu theo dependency đã pin.

```text
--- PASS: TestPolicyAndExtAuthz (0.00s)
--- PASS: TestVerifiedSessionToFoundationHTTPAndCache (0.01s)
--- PASS: TestRealJWTVerification (0.11s)
--- PASS: TestSecureSnapshotReplacesFixture (0.02s)
--- PASS: TestSessionTrustedGRPCAndLogout (0.01s)
--- PASS: TestPendingAcrossReplicas (0.00s)
    solution_test.go:114: COURSE_DATABASE_DSN absent: assembled PostgreSQL flow not executed
--- SKIP: TestIdentityDataSQL (0.00s)
PASS
ok  	example.com/learn/identity032	(cached)
?   	example.com/learn/identity032/cmd/fixture	[no test files]
?   	example.com/learn/identity032/cmd/gateway	[no test files]
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
