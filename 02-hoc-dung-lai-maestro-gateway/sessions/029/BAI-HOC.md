# Buổi 029 — Authorization theo role, tenant và resource qua Envoy ext_authz

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E04 — Danh tính và phân quyền](../../epics/04-danh-tinh-va-phan-quyen.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../028/BAI-HOC.md) · [Session tiếp](../030/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Có danh tính hợp lệ vẫn phải bị từ chối nếu thiếu quyền trên operation/resource.

**Người hướng dẫn phân tích:** Ta phân tích principal, method và resource scope trước khi viết ext_authz response.

**Quyết định và trade-off:** Chỉ role check dễ làm nhưng bỏ tenant/resource; PDP có lookup/policy freshness thêm dependency, phù hợp yêu cầu kiểm quyền cụ thể.

**Plan của bước này:** Tạo trusted principal → lấy resource theo scope → evaluate role/operation/freshness → allow/deny → overwrite metadata tin cậy.

**Nghiệm thu và điều cần quan sát:** Unknown role, sai tenant/resource, stale policy hoặc identity lỗi bị từ chối theo lab; chưa thay đầy đủ RBAC v2 của sản phẩm.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn thiết kế được quyết định authorization dựa trên principal đã xác minh, method và resource thuộc tenant nào. Bạn triển khai service gRPC theo API ext_authz thật của Envoy, trả header overwrite trên nhánh allow và deny khi identity/policy/resource không đạt. Bạn nhận ra vai trò khác nhau của Envoy, Authorino và control-plane policy.

## 2. Fundamental concepts

Authentication trả lời danh tính là gì. Authorization trả lời danh tính đó được thực hiện hành động nào trên tài nguyên nào. Lab dùng policy nhỏ: reader được GET, operator được GET/PATCH, tenant của principal phải bằng tenant của resource và policy phải còn fresh. Role không được liệt kê thì không có quyền, kể cả tên nghe giống admin.

Tenant của resource phải đến từ repository với điều kiện tenant, không lấy từ query hoặc header client. Lookup nhận principal đã xác minh để truy vấn composite key `(tenant_id,id)`. Điều này vừa tránh lộ tồn tại tài nguyên tenant khác vừa xử lý trường hợp hai tenant cùng có device ID 1.

Envoy ext_authz là protocol cho proxy hỏi một service ngoài trước khi forward request. Authorino là một implementation có thể xác thực nhiều loại credential, gọi metadata service và phát header thành công. Go Authorizer trong lab là một implementation tối giản khác; nó không khởi chạy Authorino bên trong Go và không thay thế toàn bộ AuthConfig hiện tại.

## 3. Mental model

Dòng chảy là credential → verified principal → resource lookup → policy → decision. Header `x-tenant-id` của client chỉ là dữ liệu không đáng tin; header cùng tên do một auth boundary đã kiểm tra phát ra mới có thể được backend dùng khi kết nối đến từ đúng boundary.

Control-plane hiện tại có `PolicyReader`, policy snapshot và thời hạn stale trong `modules/infra/control/internal/authz/policy.go`. Khi chưa tải được hoặc snapshot quá cũ, hệ thống deny. Biến Fresh trong bài chỉ giúp học quyết định đó bằng test; nó không giả vờ đã có database policy polling. Milestone giữ policy tĩnh được lập trình rõ ràng, nên không tuyên bố đồng bộ role như sản phẩm.

## 4. Worked examples

`Check` đọc HTTP attribute từ protobuf ext_authz, chuyển header cho resolver xác thực, parse route `/v1/devices/{id}`, tra resource và gọi policy. Nhánh allow trả `HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD` cho user, tenant và roles. Khi có internal boundary secret cấu hình, response còn thêm token cho trusted backend hop.

Test cố gửi tenant giả và role operator qua request. Resolver fixture trả một reader tenant-a đã được giả định xác minh; test chỉ kiểm tra phần policy/protocol, không tự tuyên bố fixture là một JWT đã kiểm tra. Test của 026 và milestone 032 bổ sung phần verification và session thực. Method PATCH, tenant sai, policy stale và resolver lỗi đều phải deny.

Trong cấu hình hiện tại, `deploy/base/authorino/authconfig.yaml` gọi user service verify session rồi normalize claim và phát các header tương ứng. Bạn nên đọc file đó để đối chiếu selector, sharedSecretRef và response header, nhưng không sao chép Secret môi trường vào bài học. Lab 032 dùng trực tiếp Go ext_authz để giữ toàn bộ đường đi có thể đọc được trong source.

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

Policy kiểm tra cả danh tính, tenant của resource và loại thao tác. Một token hợp lệ vẫn có thể bị từ chối khi truy cập resource của tenant khác.

## 5. Why & Trade-offs

Auth boundary chỉ có ý nghĩa khi backend không mở cửa cho client tự mang trusted header tới. Buổi 032 dùng internal token riêng cùng listener loopback để kiểm tra trusted hop; môi trường cluster cần network policy hoặc mTLS và cơ chế assertion như hệ thống hiện tại. Internal token là credential server-to-server, không đưa ra response HTTP cho browser.

Deny có thể trả 401 hoặc 403 theo quy ước API; lab dùng HTTP 403 cho mọi ext_authz denial để tránh lộ chi tiết policy, còn status gRPC vẫn phân biệt Unauthenticated. `failure_mode_allow` phải false cho protected route. Authorino CRD và YAML schema cần được kiểm tra trên phiên bản cluster thực tế; test Go không xác nhận việc deploy CRD thành công.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Viết bảng reader/operator với GET/PATCH và tenant-a/tenant-b.
2. Implement Allow theo default deny, rồi Check bằng protobuf API của Envoy.
3. Gửi request headers tự khai operator và tenant khác; resolver fixture vẫn quyết định identity duy nhất.
4. Kiểm tra response allow dùng overwrite, response deny không có trusted headers và stale policy bị deny.
5. Đối chiếu AuthConfig của repository với Go service trong bài: thành phần nào thực hiện authentication, metadata lookup, authorization và header emission?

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
module example.com/learn/identity029

go 1.25.7

require (
	github.com/coreos/go-oidc/v3 v3.20.0
	github.com/envoyproxy/go-control-plane/envoy v1.37.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
	go.opentelemetry.io/otel/sdk/metric v1.45.0
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)

require (
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	github.com/go-jose/go-jose/v4 v4.1.4 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/oauth2 v0.36.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)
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

#### `solution.go`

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

#### `solution_test.go`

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

### Chạy và đọc kết quả

```sh
go mod tidy
go test -race -v ./...
```

`go.sum` được Go tạo từ các dependency đã pin; giữ file đó cùng module của bạn. Không cần một phiên bản CLI Goose riêng vì code gọi provider API của Goose.

Test resolver là fixture policy, không phải một IdP. Bản milestone dùng cookie resolver đọc Redis thật qua go-redis; deploy Authorino là recipe riêng, không phải điều suite này đã chạy.

### Bằng chứng kiểm tra bản lời giải

Trong lần biên soạn, source trên được extract sang module tạm và chạy race-enabled Go tests. Go toolchain là 1.26.5; module khai báo baseline Go 1.25.7. Một số command/package có thể cần Go tối thiểu theo dependency đã pin.

```text
--- PASS: TestPolicyAndExtAuthz (0.00s)
PASS
ok  	example.com/learn/identity029	1.017s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
