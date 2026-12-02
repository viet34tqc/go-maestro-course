# Buổi 033 — Tạo business module từ contract đến registration

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [write/realtime flow](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E06 — Nghiệp vụ và migration](../../epics/06-nghiep-vu-va-migration.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../032/BAI-HOC.md) · [Session tiếp](../034/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Đưa một chức năng nghiệp vụ mới lên Maestro từ contract đến serving RPC.

**Người hướng dẫn phân tích:** Ta theo operation xuyên các boundary để không bỏ registration, tenant/capability hay mapping.

**Quyết định và trade-off:** Dồn logic vào handler nhanh lúc đầu; tách domain/provider/delivery có wiring nhưng dễ giữ contract và test mỗi boundary.

**Plan của bước này:** Chốt operation/acceptance → proto/domain → provider adapter → handler → register service/descriptor/route theo môi trường.

**Nghiệm thu và điều cần quan sát:** Request sai tenant không gọi provider; module test pass chưa là operation đã phục vụ qua Envoy.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn có thể đi từ một operation trong OpenAPI đến protobuf, domain interface, provider adapter, handler và registration. Bạn nhận diện được chỗ nào là contract công khai, chỗ nào là business rule và chỗ nào chỉ thuộc deployment. Khi kết thúc bài, bạn có một module nhỏ có kiểm tra tenant trước khi gọi provider và biết chính xác những mảnh phải thêm để module xuất hiện qua Envoy.

## 2. Fundamental concepts

Maestro hiện có các core module `broadband`, `access`, `reporting`, `techtoolbox` và `batchfw`. Chúng không chỉ là các thư mục chứa HTTP handler. Ví dụ, `modules/core/reporting/pb/reporting.proto` định nghĩa `ReportingService`; `internal/handlers/handlers.go` gọi `pb.RegisterReportingServiceServer`; `internal/handlers/server.go` chuyển RPC sang handler nghiệp vụ. Adapter AO của reporting triển khai repository thuộc domain, còn `cmd/server/main.go` sở hữu process lifecycle.

Trong access, `cmd/server/main.go` còn mở Redis, cấu hình tenant router, tạo gRPC server với backend authentication, metrics, tracing và validation interceptors, đăng ký health rồi gửi descriptor lên control plane bằng `xdsregistration.RegisterWithRetry`. Nếu chỉ viết một hàm Go trả JSON thì chuỗi này chưa được nối. Cũng không được coi health đang phục vụ là bằng chứng descriptor đã được Envoy ACK.

Contract phải nói rõ path, method, presence, authorization, default và error. Domain dùng kiểu dữ liệu của nghiệp vụ; nó không nên nhận cả `http.Request`, token Keycloak hoặc AO response chưa chuẩn hóa. Interface `DeviceRepository` cho phép cùng một module nhận adapter AO hoặc EX tùy tenant router. Test fake triển khai interface này nhưng không giả vờ rằng fake đã kiểm tra integration AO.

## 3. Mental model

Hãy xem module như một chuỗi chuyển đổi có kiểm soát: OpenAPI operation → protobuf request → validation → trusted principal → domain operation → tenant-selected adapter → domain result → protobuf response. Generated service registration nối RPC method với server. Descriptor và xDS registration nối method đó với HTTP route ở Envoy. Hai đường nối này độc lập; thiếu một đường thì client vẫn không gọi được endpoint.

Trong ví dụ chạy được dưới đây, ta kiểm tra domain boundary bằng Go thuần để người học không cần private import. Phần gRPC dùng generated service của milestone transport 017–024. Khi thêm operation thật, phải tạo generated request/response từ contract tương ứng; không thay `DeviceService` bằng một raw HTTP mux rồi gọi đó là Maestro.

## 4. Worked examples

Bắt đầu với operation `GET /v1/devices/{device_id}` của milestone transport. `device_id` phải có mặt; tenant lấy từ principal đã xác minh, không lấy từ body. `DeviceModule.Get` kiểm tra principal trước khi truy cập repository, rồi kiểm tra tenant của kết quả. Điều này bảo vệ cả lỗi chọn adapter và lỗi provider trả dữ liệu sai.

Đọc `BAI-HOC.md`, chạy `TestModuleBoundary`, sau đó đặt `DeviceModule` phía sau `transport.DeviceServer` trong milestone transport. Generated handler nhận request, lấy tenant từ trusted context, gọi module, chuyển `ErrDenied` sang `PermissionDenied` và chuyển provider unavailable sang `Unavailable`. Không đưa nguyên error body provider ra client.

Khi nhân rộng ra mọi endpoint, lập một dòng cho từng cặp method/path trong OpenAPI: operationId, generated RPC, domain method, adapter, tenant policy, parity fixtures, registry entry và descriptor version. Endpoint chưa có dòng test không được đánh dấu đã migrate. Các module reporting, access, broadband và techtoolbox có request và lifecycle khác nhau; sao chép skeleton không đồng nghĩa sao chép đúng behavior.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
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
```

Authorization nằm trước provider call. Kiểm tra tenant của kết quả giúp phát hiện adapter hoặc upstream trả nhầm dữ liệu, kể cả khi tenant truyền vào ban đầu đã đúng.

## 5. Why & Trade-offs

Tách domain khỏi transport làm số kiểu dữ liệu tăng lên nhưng khiến test business rule không phụ thuộc Envoy. Dùng interface quá rộng lại tạo coupling: một repository có hàng trăm method sẽ buộc mọi adapter biết cả hệ thống. Chia theo use case đủ nhỏ để provider fake có thể thể hiện đúng hợp đồng.

Một module mới chỉ được coi là tích hợp khi codegen có thể lặp lại, service được register, descriptor hợp lệ, control plane nhận registration, Envoy ACK và positive/negative request đều đúng. Không thể kết luận toàn bộ endpoint hiện tại đã được dựng lại từ một endpoint mẫu.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn có thể đi từ một operation trong OpenAPI đến protobuf, domain interface, provider adapter, handler và registration. Bạn nhận diện được chỗ nào là contract công khai, chỗ nào là business rule và chỗ nào chỉ thuộc deployment. Khi kết thúc bài, bạn có một module nhỏ có kiểm tra tenant trước khi gọi provider và biết chính xác những mảnh phải thêm để module xuất hiện qua Envoy.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Vẽ chuỗi contract → generated RPC → handler → domain → adapter → registration cho module reporting bằng các file thực đã nêu trong bài.

2. Viết `DeviceModule.Get` với authorization trước provider, validation device ID và kiểm tra tenant ở response. Không đọc `X-Tenant-ID` trực tiếp trong domain.

3. Chạy positive read, denied cross-tenant, missing device và adapter trả nhầm tenant. Sau đó nêu các bước còn thiếu để RPC xuất hiện qua Envoy.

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

Lời giải tập trung vào invariant của bài: Vẽ chuỗi contract → generated RPC → handler → domain → adapter → registration cho module reporting bằng các file thực đã nêu trong bài.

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
	"errors"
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
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"testing"
)

type repo33 struct {
	calls  int
	tenant string
}

func (r *repo33) Get(_ context.Context, tenant, id string) (Device, error) {
	r.calls++
	return Device{ID: id, Tenant: r.tenant, Model: "m1"}, nil
}
func TestModuleBoundary(t *testing.T) {
	r := &repo33{tenant: "a"}
	m := DeviceModule{Repository: r}
	ctx := WithPrincipal(context.Background(), Principal{Tenant: "a", CanRead: true})
	if _, err := m.Get(ctx, "b", "d1"); err != ErrDenied || r.calls != 0 {
		t.Fatal("tenant must be checked before provider", err)
	}
	if _, err := m.Get(ctx, "a", ""); err != ErrInvalid {
		t.Fatal(err)
	}
	d, err := m.Get(ctx, "a", "d1")
	if err != nil || d.Model != "m1" {
		t.Fatal(d, err)
	}
	r.tenant = "b"
	if _, err = m.Get(ctx, "a", "d1"); err != ErrDenied {
		t.Fatal("adapter leaked foreign tenant")
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

#### `device.proto`

```proto
syntax = "proto3";
package course.business.v1;
option go_package = "example.com/learn/maestro-business/pb;pb";
import "google/api/annotations.proto";
service Inventory {
  rpc GetDevice(GetDeviceRequest) returns (DeviceResponse) {
    option (google.api.http) = { get: "/business/v1/devices/{device_id}" };
  }
}
message GetDeviceRequest { string device_id = 1; }
message DeviceResponse { string device_id = 1; string model = 2; }
```

Đây là contract cho bước mở rộng, không được dùng trùng route `/v1/devices` của transport milestone. Dùng toolchain và include path Google API đã pin ở 017–024 để generate Go, gRPC và descriptor. Sau codegen, server phải embed `pb.UnimplementedInventoryServer`, triển khai `GetDevice` và gọi `pb.RegisterInventoryServer(grpcServer, server)`. Lấy tenant từ context trusted interceptor trước khi gọi domain; không thêm tenant public vào protobuf chỉ để bỏ qua auth.

Bổ sung descriptor vào registration control plane cùng service full name `course.business.v1.Inventory`, backend address và version. Chỉ publish snapshot sau validation; kiểm tra ACK/NACK ở Envoy. Contract minh họa này chưa được generate hoặc phục vụ trong kết quả test domain của bài.

### 5. Why & Trade-offs

Tách domain khỏi transport làm số kiểu dữ liệu tăng lên nhưng khiến test business rule không phụ thuộc Envoy. Dùng interface quá rộng lại tạo coupling: một repository có hàng trăm method sẽ buộc mọi adapter biết cả hệ thống. Chia theo use case đủ nhỏ để provider fake có thể thể hiện đúng hợp đồng.

Một module mới chỉ được coi là tích hợp khi codegen có thể lặp lại, service được register, descriptor hợp lệ, control plane nhận registration, Envoy ACK và positive/negative request đều đúng. Không thể kết luận toàn bộ endpoint hiện tại đã được dựng lại từ một endpoint mẫu.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
