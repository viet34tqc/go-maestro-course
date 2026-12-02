# Buổi 024 — Lắp transport milestone và kiểm tra tích hợp

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../023/BAI-HOC.md) · [Session tiếp](../025/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Ghép HTTP gateway với backend thật và dùng lại logic foundation đã học.

**Người hướng dẫn phân tích:** Ta giữ canonical API transport, bridge vào Service.Get thay vì tạo một lookup khác không có tenant/cache/error policy.

**Quyết định và trade-off:** Demo trả device cố định dễ smoke nhưng bỏ mất nghiệp vụ; bridge thêm mapping domain↔protobuf nhưng giữ một nguồn business logic.

**Plan của bước này:** Lấy source milestone → codegen → dựng control/backend → validate snapshot → nối bridge → smoke HTTP qua Envoy khi đủ môi trường.

**Nghiệm thu và điều cần quan sát:** Tách kết quả codegen, bufconn, xDS và Envoy; ghi rõ identity còn fixture đến mốc E04/E05.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Lắp protobuf codegen, registry, control plane ADS, listener/transcoder/routes và gRPC backend thành một bộ source thống nhất. Bạn có thể chạy từng process theo đúng thứ tự, kiểm failure path, phân biệt phần đã test với phần cần Envoy thật và gắn backend vào Service.Get của foundation.

## 2. Fundamental concepts

Một lát cắt đầy đủ có hai luồng độc lập. Luồng cấu hình đi từ backend mang descriptor tới registration HTTP, registry validation, snapshot builder, cache và ADS, rồi Envoy ACK/NACK. Luồng dữ liệu đi từ HTTP client qua Lua fixture boundary, JSON transcoder, tenant-aware route, HTTP/2 cluster và gRPC DeviceServer. Luồng dữ liệu không gọi control plane trên mỗi request.

Bản source dưới dùng module example.com/learn/maestro-transport và protobuf package course.v1. api/course.proto là hợp đồng nguồn; pb/course.pb.go và pb/course_grpc.pb.go được protoc sinh; api/course.pb là binary descriptor closure, không chép bằng mắt từ Markdown. FileDescriptorSet bao gồm public google API annotations/http schema được cung cấp trong lời giải cùng descriptor.proto của protoc. Không phụ thuộc đường dẫn repository gốc.

Control plane chỉ chấp nhận fixture service core ở loopback19090, và registration cấm trùng. Snapshot tạo STATIC cluster core, listener loopback18080 có inline route, không có RDS/EDS rời. Backend đăng ký descriptor trước Serve, vì vậy 201 vẫn có khoảng trễ trước readiness. Envoy bootstrap dùng node course-envoy để nhận snapshot; log ACK theo type và nonce cho biết tiến trình đã hiểu đề nghị ở mức nào.

DeviceServer có Lookup callback để transport không sở hữu nghiệp vụ. Nếu không cài Lookup, response là fixture để kiểm dây nối. Module bridge trong milestone cài Lookup bằng foundation.Service.Get với hai HTTP adapters và cache đã học, bảo toàn online optional và map domain error sang gRPC status. API mới /v1/devices/x có contract ProtoJSON riêng; nó không tự biến thành parity endpoint /devices/x cũ.

Trust vẫn chỉ là demo: Lua ghi đè tenant-a, gRPC interceptor kiểm metadata từ hop được giả định tin cậy. Chặng identity phải thay fixture và bảo vệ direct backend access. Không có TLS/OIDC/PostgreSQL/Redis ở bản transport này. Bộ test đã chạy chứng minh codegen, protobuf semantics, bufconn gRPC và snapshot validation; HTTP xuyên Envoy chỉ được xác nhận khi thực sự chạy binary theo checklist.

## 3. Mental model

Đường ray cấu hình xây trước để tàu request chạy sau. Bản đồ có thể có trong registry mà chưa được Envoy nhận, Envoy có thể ACK mà backend chưa sẵn sàng, và backend có thể trả fixture đúng dù adapter nghiệp vụ chưa được nối. Mỗi điểm cần một bằng chứng riêng.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 024 bổ sung lớp **Lắp transport milestone và kiểm tra tích hợp**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

TestDeviceTransport gọi generated client tới generated DeviceService server qua bufconn, kiểm missing/duplicate tenant, negative limit và int64 JSON. TestAssembledSnapshot đọc chính descriptor do protoc tạo, đăng ký nó rồi build listener/cluster v3 thật. Quy trình ngoài test mở control, backend, Envoy và curl mới kiểm được HTTP→transcoder→gRPC. MILESTONE-TRANSPORT cung cấp cả module bridge để kiểm cùng service/provider/cache của chặng trước.

File `transport/integration_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"context"
	"encoding/json"
	"example.com/learn/maestro-transport/pb"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"net"
	"os"
	"testing"
	"time"
)

func TestDeviceTransport(t *testing.T) {
	l := bufconn.Listen(1 << 20)
	gs := grpc.NewServer(grpc.UnaryInterceptor(TenantFromTrustedMetadata))
	pb.RegisterDeviceServiceServer(gs, DeviceServer{})
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	conn, e := grpc.NewClient("passthrough:///device", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	client := pb.NewDeviceServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e = client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a"))
	d, e := client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1"})
	if e != nil || d.TenantId != "tenant-a" {
		t.Fatal(d, e)
	}
	b, e := protojson.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	if m["revision"] != "9007199254740993" {
		t.Fatal(m)
	}
	bad := int32(-1)
	if _, e = client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1", Limit: &bad}); status.Code(e) != codes.InvalidArgument {
		t.Fatal(e)
	}
	duplicate := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a", "x-tenant-id", "tenant-b"))
	if _, e = client.GetDevice(duplicate, &pb.GetDeviceRequest{DeviceId: "cpe-1"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
}
func TestAssembledSnapshot(t *testing.T) {
	b, e := os.ReadFile("../api/course.pb")
	if e != nil {
		t.Fatal(e)
	}
	svc := Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: "127.0.0.1", Port: 19090, Descriptor: b}
	var r Registry
	if e = r.Register(svc); e != nil {
		t.Fatal(e)
	}
	s, e := BuildSnapshot("v1", r.List()[0])
	if e != nil {
		t.Fatal(e)
	}
	if len(s.GetResources(resource.ClusterType)) != 1 || len(s.GetResources(resource.ListenerType)) != 1 {
		t.Fatal("missing resources")
	}
}

func TestAuthzSnapshot(t *testing.T) {
	b, e := os.ReadFile("../api/course.pb")
	if e != nil {
		t.Fatal(e)
	}
	s, e := BuildSnapshotWithAuthz("authz-v1", Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: "127.0.0.1", Port: 19090, Descriptor: b}, "127.0.0.1", &AuthzEndpoint{Host: "127.0.0.1", Port: 19091})
	if e != nil {
		t.Fatal(e)
	}
	if len(s.GetResources(resource.ClusterType)) != 2 {
		t.Fatal("missing authorization cluster")
	}
	l := s.GetResources(resource.ListenerType)["http"].(*listener.Listener)
	m := new(hcm.HttpConnectionManager)
	if e = l.FilterChains[0].Filters[0].GetTypedConfig().UnmarshalTo(m); e != nil {
		t.Fatal(e)
	}
	if len(m.HttpFilters) != 4 || m.HttpFilters[1].Name != "envoy.filters.http.ext_authz" || m.HttpFilters[2].Name != "envoy.filters.http.grpc_json_transcoder" {
		t.Fatal("wrong filter order", m.HttpFilters)
	}
}
```

## 5. Why & Trade-offs

Nhúng descriptor bytes trong listener giúp Envoy không cần mount schema riêng nhưng làm LDS resource lớn hơn. STATIC endpoint thuận tiện local lab, trong orchestration cần DNS hoặc EDS và health checks. Control registration loopback giới hạn phạm vi demo; production cần auth, upsert/lease và persistence. Giữ phạm vi này rõ giúp thay từng lớp mà không nhận nhầm test cấu trúc là end-to-end.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Lưu toàn bộ file trong lời giải theo cây thư mục, chạy protoc thật, tải dependencies đã pin và chạy go test -race. Mở control/backend theo milestone, kiểm registration sai và đúng, ADS ACK/NACK, rồi nếu có Envoy hãy kiểm curl thành công, invalid limit và tenant header giả. Sau đó dùng module bridge foundation để chứng minh request gRPC thật gọi Service.Get thay fixture. Ghi kết quả theo mức codegen/unit/protocol/process/Envoy; không gộp thành một chữ pass.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 024 bổ sung lớp **Lắp transport milestone và kiểm tra tích hợp**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 024 bổ sung lớp **Lắp transport milestone và kiểm tra tích hợp**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

Tạo thư mục lab riêng và lưu tất cả file sau theo đúng tên. Không chép code fence. Các bài dùng cùng bộ phiên bản transport đã pin để dễ đối chiếu; go.mod có thể giữ dependency chưa dùng ở một lab nhỏ. `go.sum` được Go sinh khi tải dependency công khai.

Cần Go >=1.25, protoc có proto3 optional (đã kiểm với protoc 34.1), protoc-gen-go v1.36.11, protoc-gen-go-grpc v1.6.2. Các plugin là executable build tool; không phải imports runtime. Máy mới có thể cài vào thư mục tools riêng (cần mạng):

```sh
mkdir -p .tools/bin
GOBIN="$PWD/.tools/bin" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
GOBIN="$PWD/.tools/bin" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
export PATH="$PWD/.tools/bin:$PATH"
protoc --version
protoc-gen-go --version
protoc-gen-go-grpc --version
protoc -Iapi -Ithird_party --go_out=. --go_opt=module=example.com/learn/maestro-transport --go-grpc_out=. --go-grpc_opt=module=example.com/learn/maestro-transport --include_imports --descriptor_set_out=api/course.pb api/course.proto
go mod download
go test -mod=mod -race -count=1 ./...
```

Cài protoc từ bản phát hành phù hợp hệ điều hành và giữ include/google/protobuf/descriptor.proto đi cùng binary. Nếu installation không tự tìm include, thêm `-I/path/to/protoc/include` vào lệnh. Public google/api/*.proto trong lời giải là schema đầy đủ bỏ comments, giữ field numbers/options; nguồn gốc googleapis, Apache-2.0. Generated pb/ và descriptor binary sinh từ lệnh trên, không phải file phải tải từ repository riêng.

#### `go.mod`

```text
module example.com/learn/maestro-transport

go 1.25.0

require (
	github.com/envoyproxy/go-control-plane v0.14.0
	github.com/envoyproxy/go-control-plane/envoy v1.37.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)

require (
	cel.dev/expr v0.25.2 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/envoyproxy/go-control-plane/ratelimit v0.1.0 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

require (
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `api/course.proto`

```protobuf
syntax = "proto3";
package course.v1;
option go_package = "example.com/learn/maestro-transport/pb;pb";
import "google/api/annotations.proto";
message GetDeviceRequest { string device_id = 1; optional int32 limit = 2; }
message Device { string device_id = 1; string tenant_id = 2; int64 revision = 3; string display_name = 4; optional bool online = 5; }
service DeviceService {
 rpc GetDevice(GetDeviceRequest) returns (Device) {
  option (google.api.http) = {get: "/v1/devices/{device_id}"};
 }
}
```

#### `api/openapi.yaml`

```yaml
openapi: 3.0.3
info: {title: Course transport, version: 1.0.0}
paths:
  /v1/devices/{device_id}:
    get:
      operationId: getDevice
      parameters:
      - {name: device_id, in: path, required: true, schema: {type: string, minLength: 1}}
      - {name: limit, in: query, schema: {type: integer, format: int32, minimum: 0}}
      responses:
        '200':
          description: Device
          content:
            application/json:
              schema:
                type: object
                properties:
                  deviceId: {type: string}
                  tenantId: {type: string}
                  displayName: {type: string}
                  online: {type: boolean, nullable: true}
                  revision: {type: string, pattern: '^-?[0-9]+$'}
        '400': {description: Invalid argument}
        '401': {description: Missing trusted identity}
```

#### `cmd/backend/main.go`

```go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	backendPort, e := transport.BackendPort()
	if e != nil {
		return e
	}
	descriptor, e := os.ReadFile(transport.Env("DESCRIPTOR_PATH", "api/course.pb"))
	if e != nil {
		return e
	}
	body, e := json.Marshal(transport.Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: transport.Env("BACKEND_HOST", "127.0.0.1"), Port: backendPort, Descriptor: descriptor})
	if e != nil {
		return e
	}
	l, e := net.Listen("tcp", transport.Env("GRPC_ADDR", "127.0.0.1:19090"))
	if e != nil {
		return e
	}
	s := grpc.NewServer(grpc.UnaryInterceptor(transport.TenantFromTrustedMetadata))
	pb.RegisterDeviceServiceServer(s, transport.DeviceServer{})
	// Serving begins only after registration succeeds; control-plane ACK is separate.
	requestCtx, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	req, e := http.NewRequestWithContext(requestCtx, "POST", transport.Env("CONTROL_REGISTER_URL", "http://127.0.0.1:18001/register"), bytes.NewReader(body))
	if e != nil {
		l.Close()
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	response, e := http.DefaultClient.Do(req)
	if e != nil {
		l.Close()
		return e
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		l.Close()
		return fmt.Errorf("registration status %d", response.StatusCode)
	}
	return transport.Run(ctx, l, s)
}
```

#### `cmd/control/main.go`

```go
package main

import (
	"context"
	"encoding/json"
	"example.com/learn/maestro-transport/transport"
	"fmt"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"google.golang.org/grpc"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	backendPort, e := transport.BackendPort()
	if e != nil {
		return e
	}
	authz, e := transport.AuthzFromEnv()
	if e != nil {
		return e
	}
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	var registry transport.Registry
	var mu sync.Mutex
	version := 0
	callbacks := server.CallbackFuncs{StreamRequestFunc: func(_ int64, r *discovery.DiscoveryRequest) error {
		if r.ResponseNonce != "" {
			log.Printf("xDS type=%s version=%s nonce=%s error=%v", r.TypeUrl, r.VersionInfo, r.ResponseNonce, r.ErrorDetail)
		}
		return nil
	}}
	gs := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(gs, server.NewServer(ctx, snapshots, callbacks))
	l, e := net.Listen("tcp", transport.Env("XDS_ADDR", "127.0.0.1:18000"))
	if e != nil {
		return e
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		defer r.Body.Close()
		var s transport.Service
		if e := json.NewDecoder(r.Body).Decode(&s); e != nil {
			http.Error(w, "bad registration", 400)
			return
		}
		if s.Name != "core" || s.ProtoService != "course.v1.DeviceService" || s.Host != transport.Env("BACKEND_HOST", "127.0.0.1") || s.Port != backendPort {
			http.Error(w, "unsupported fixture endpoint", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		// Build candidate first; a rejected candidate must not become registry state.
		candidate, e := transport.BuildSnapshotWithAuthz(fmt.Sprint(version+1), s, transport.Env("LISTENER_HOST", "127.0.0.1"), authz)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		if e = registry.Register(s); e != nil {
			http.Error(w, e.Error(), 409)
			return
		}
		version++
		if e = snapshots.SetSnapshot(r.Context(), "course-envoy", candidate); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	hs := &http.Server{Addr: transport.Env("REGISTRATION_ADDR", "127.0.0.1:18001"), Handler: mux, ReadHeaderTimeout: 2 * time.Second}
	hl, e := net.Listen("tcp", hs.Addr)
	if e != nil {
		l.Close()
		return e
	}
	errors := make(chan error, 2)
	go func() { errors <- transport.Run(ctx, l, gs) }()
	go func() {
		e := hs.Serve(hl)
		if e == http.ErrServerClosed {
			e = nil
		}
		errors <- e
	}()
	select {
	case <-ctx.Done():
	case e = <-errors:
		cancel()
		shutdown, c := context.WithTimeout(context.Background(), time.Second)
		defer c()
		hs.Shutdown(shutdown)
		<-errors
		return e
	}
	shutdown, c := context.WithTimeout(context.Background(), time.Second)
	defer c()
	if e = hs.Shutdown(shutdown); e != nil {
		hs.Close()
	}
	first := <-errors
	second := <-errors
	if first != nil {
		return first
	}
	return second
}
```

#### `configs/envoy.container.yaml`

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
    type: STRICT_DNS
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
            address: {socket_address: {address: control, port_value: 18000}}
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

#### `third_party/google/api/annotations.proto`

```protobuf
syntax = "proto3";
package google.api;
import "google/api/http.proto";
import "google/protobuf/descriptor.proto";
option go_package = "google.golang.org/genproto/googleapis/api/annotations;annotations";
option java_multiple_files = true;
option java_outer_classname = "AnnotationsProto";
option java_package = "com.google.api";
option objc_class_prefix = "GAPI";
extend google.protobuf.MethodOptions {
  HttpRule http = 72295728;
}
```

#### `third_party/google/api/http.proto`

```protobuf
syntax = "proto3";
package google.api;
option go_package = "google.golang.org/genproto/googleapis/api/annotations;annotations";
option java_multiple_files = true;
option java_outer_classname = "HttpProto";
option java_package = "com.google.api";
option objc_class_prefix = "GAPI";
message Http {
  repeated HttpRule rules = 1;
  bool fully_decode_reserved_expansion = 2;
}
message HttpRule {
  string selector = 1;
  oneof pattern {
    string get = 2;
    string put = 3;
    string post = 4;
    string delete = 5;
    string patch = 6;
    CustomHttpPattern custom = 8;
  }
  string body = 7;
  string response_body = 12;
  repeated HttpRule additional_bindings = 11;
}
message CustomHttpPattern {
  string kind = 1;
  string path = 2;
}
```

#### `transport/ads_test.go`

```go
package transport

import (
	"context"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	rpcstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"os"
	"testing"
	"time"
)

func TestADS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	s, e := assembled(t, "v1")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, "course-envoy", s); e != nil {
		t.Fatal(e)
	}
	events := make(chan *discovery.DiscoveryRequest, 8)
	callbacks := server.CallbackFuncs{StreamRequestFunc: func(_ int64, r *discovery.DiscoveryRequest) error { events <- r; return nil }}
	gs := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(gs, server.NewServer(ctx, snapshots, callbacks))
	l := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	c, e := grpc.NewClient("passthrough:///ads", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	stream, e := discovery.NewAggregatedDiscoveryServiceClient(c).StreamAggregatedResources(ctx)
	if e != nil {
		t.Fatal(e)
	}
	send := func(r *discovery.DiscoveryRequest) {
		t.Helper()
		if e := stream.Send(r); e != nil {
			t.Fatal(e)
		}
	}
	node := &core.Node{Id: "course-envoy"}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType})
	response, e := stream.Recv()
	if e != nil || response.VersionInfo != "v1" || len(response.Resources) != 1 {
		t.Fatal(response, e)
	}
	<-events
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce})
	select {
	case r := <-events:
		if r.ErrorDetail != nil || r.ResponseNonce != response.Nonce {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	next, e := assembled(t, "v2")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, node.Id, next); e != nil {
		t.Fatal(e)
	}
	response, e = stream.Recv()
	if e != nil || response.VersionInfo != "v2" {
		t.Fatal(response, e)
	}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce, ErrorDetail: &rpcstatus.Status{Code: 3, Message: "simulated invalid resource"}})
	select {
	case r := <-events:
		if r.ErrorDetail == nil || r.VersionInfo != "v1" {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	// This is a protocol-level simulated NACK, not an Envoy validation run.
}

func assembled(t *testing.T, version string) (*cache.Snapshot, error) {
	t.Helper()
	b, e := os.ReadFile("../api/course.pb")
	if e != nil {
		return nil, e
	}
	return BuildSnapshot(version, Service{Name: "core", Host: "127.0.0.1", Port: 19090, ProtoService: "course.v1.DeviceService", Descriptor: b})
}
```

#### `transport/config.go`

```go
package transport

import (
	"fmt"
	"os"
	"strconv"
)

func Env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func BackendPort() (uint32, error) {
	v, e := strconv.ParseUint(Env("BACKEND_PORT", "19090"), 10, 16)
	if e != nil || v == 0 {
		return 0, fmt.Errorf("BACKEND_PORT must be 1..65535")
	}
	return uint32(v), nil
}

func AuthzFromEnv() (*AuthzEndpoint, error) {
	enabled, e := strconv.ParseBool(Env("AUTHZ_ENABLED", "false"))
	if e != nil {
		return nil, e
	}
	if !enabled {
		return nil, nil
	}
	port, e := strconv.ParseUint(Env("AUTHZ_PORT", "19091"), 10, 16)
	if e != nil || port == 0 {
		return nil, fmt.Errorf("AUTHZ_PORT must be 1..65535")
	}
	return &AuthzEndpoint{Host: Env("AUTHZ_HOST", "127.0.0.1"), Port: uint32(port)}, nil
}
```

#### `transport/device.go`

```go
package transport

import (
	"context"
	"example.com/learn/maestro-transport/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"regexp"
)

type tenantKey struct{}

func TenantFromTrustedMetadata(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	v := md.Get("x-tenant-id")
	if len(v) != 1 || (v[0] != "tenant-a" && v[0] != "tenant-b") {
		return nil, status.Error(codes.Unauthenticated, "trusted tenant required")
	}
	// Trust comes from a restricted hop, never from this string comparison.
	return next(context.WithValue(ctx, tenantKey{}, v[0]), req)
}

type DeviceServer struct {
	pb.UnimplementedDeviceServiceServer
	Lookup func(context.Context, string, string) (*pb.Device, error)
}

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (s DeviceServer) GetDevice(ctx context.Context, r *pb.GetDeviceRequest) (*pb.Device, error) {
	tenant, ok := ctx.Value(tenantKey{}).(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "principal required")
	}
	if !validID.MatchString(r.GetDeviceId()) || (r.Limit != nil && r.GetLimit() < 0) {
		return nil, status.Error(codes.InvalidArgument, "device id or limit")
	}
	if s.Lookup != nil {
		return s.Lookup(ctx, r.DeviceId, tenant)
	}
	return &pb.Device{DeviceId: r.DeviceId, TenantId: tenant, Revision: 9007199254740993}, nil
}
```

#### `transport/integration_test.go`

```go
package transport

import (
	"context"
	"encoding/json"
	"example.com/learn/maestro-transport/pb"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"net"
	"os"
	"testing"
	"time"
)

func TestDeviceTransport(t *testing.T) {
	l := bufconn.Listen(1 << 20)
	gs := grpc.NewServer(grpc.UnaryInterceptor(TenantFromTrustedMetadata))
	pb.RegisterDeviceServiceServer(gs, DeviceServer{})
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	conn, e := grpc.NewClient("passthrough:///device", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	client := pb.NewDeviceServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e = client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a"))
	d, e := client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1"})
	if e != nil || d.TenantId != "tenant-a" {
		t.Fatal(d, e)
	}
	b, e := protojson.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	if m["revision"] != "9007199254740993" {
		t.Fatal(m)
	}
	bad := int32(-1)
	if _, e = client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "cpe-1", Limit: &bad}); status.Code(e) != codes.InvalidArgument {
		t.Fatal(e)
	}
	duplicate := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a", "x-tenant-id", "tenant-b"))
	if _, e = client.GetDevice(duplicate, &pb.GetDeviceRequest{DeviceId: "cpe-1"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
}
func TestAssembledSnapshot(t *testing.T) {
	b, e := os.ReadFile("../api/course.pb")
	if e != nil {
		t.Fatal(e)
	}
	svc := Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: "127.0.0.1", Port: 19090, Descriptor: b}
	var r Registry
	if e = r.Register(svc); e != nil {
		t.Fatal(e)
	}
	s, e := BuildSnapshot("v1", r.List()[0])
	if e != nil {
		t.Fatal(e)
	}
	if len(s.GetResources(resource.ClusterType)) != 1 || len(s.GetResources(resource.ListenerType)) != 1 {
		t.Fatal("missing resources")
	}
}

func TestAuthzSnapshot(t *testing.T) {
	b, e := os.ReadFile("../api/course.pb")
	if e != nil {
		t.Fatal(e)
	}
	s, e := BuildSnapshotWithAuthz("authz-v1", Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: "127.0.0.1", Port: 19090, Descriptor: b}, "127.0.0.1", &AuthzEndpoint{Host: "127.0.0.1", Port: 19091})
	if e != nil {
		t.Fatal(e)
	}
	if len(s.GetResources(resource.ClusterType)) != 2 {
		t.Fatal("missing authorization cluster")
	}
	l := s.GetResources(resource.ListenerType)["http"].(*listener.Listener)
	m := new(hcm.HttpConnectionManager)
	if e = l.FilterChains[0].Filters[0].GetTypedConfig().UnmarshalTo(m); e != nil {
		t.Fatal(e)
	}
	if len(m.HttpFilters) != 4 || m.HttpFilters[1].Name != "envoy.filters.http.ext_authz" || m.HttpFilters[2].Name != "envoy.filters.http.grpc_json_transcoder" {
		t.Fatal("wrong filter order", m.HttpFilters)
	}
}
```

#### `transport/lifecycle.go`

```go
package transport

import (
	"context"
	"errors"
	"google.golang.org/grpc"
	"net"
	"time"
)

// Run owns listener and gRPC server. Caller owns cancelling ctx.
func Run(ctx context.Context, l net.Listener, s *grpc.Server) error {
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	select {
	case e := <-done:
		if errors.Is(e, grpc.ErrServerStopped) {
			return nil
		}
		return e
	case <-ctx.Done():
		drained := make(chan struct{})
		go func() { s.GracefulStop(); close(drained) }()
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		select {
		case <-drained:
		case <-timer.C:
			s.Stop()
			<-drained
		}
		e := <-done
		if errors.Is(e, grpc.ErrServerStopped) {
			return nil
		}
		return e
	}
}
```

#### `transport/registry.go`

```go
package transport

import (
	"fmt"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"sort"
	"sync"
)

type Service struct {
	Name, ProtoService, Host string
	Port                     uint32
	Descriptor               []byte
}
type Registry struct {
	mu       sync.RWMutex
	services map[string]Service
}

func (r *Registry) Register(s Service) error {
	if s.Name == "" || s.Host == "" || s.Port == 0 || s.Port > 65535 {
		return fmt.Errorf("invalid service endpoint")
	}
	set := new(descriptorpb.FileDescriptorSet)
	if e := proto.Unmarshal(s.Descriptor, set); e != nil {
		return e
	}
	files, e := protodesc.NewFiles(set)
	if e != nil {
		return fmt.Errorf("dependency closure: %w", e)
	}
	d, e := files.FindDescriptorByName(protoreflect.FullName(s.ProtoService))
	if e != nil {
		return e
	}
	if _, ok := d.(protoreflect.ServiceDescriptor); !ok {
		return fmt.Errorf("not a service")
	}
	s.Descriptor = append([]byte(nil), s.Descriptor...)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.services == nil {
		r.services = map[string]Service{}
	}
	if _, ok := r.services[s.Name]; ok {
		return fmt.Errorf("duplicate service")
	}
	r.services[s.Name] = s
	return nil
}
func (r *Registry) List() []Service {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Service, 0, len(r.services))
	for _, s := range r.services {
		s.Descriptor = append([]byte(nil), s.Descriptor...)
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
```

#### `transport/routes.go`

```go
package transport

import (
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	matcher "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TenantRoutes() *route.RouteConfiguration {
	out := &route.RouteConfiguration{Name: "devices"}
	vh := &route.VirtualHost{Name: "devices", Domains: []string{"*"}}
	for _, tenant := range []string{"tenant-a", "tenant-b"} {
		vh.Routes = append(vh.Routes, &route.Route{Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/course.v1.DeviceService/"}, Headers: []*route.HeaderMatcher{{Name: "x-tenant-id", HeaderMatchSpecifier: &route.HeaderMatcher_StringMatch{StringMatch: &matcher.StringMatcher{MatchPattern: &matcher.StringMatcher_Exact{Exact: tenant}}}}}}, Action: &route.Route_Route{Route: &route.RouteAction{ClusterSpecifier: &route.RouteAction_Cluster{Cluster: "core"}}}})
	}
	vh.Routes = append(vh.Routes, &route.Route{Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/"}}, Action: &route.Route_DirectResponse{DirectResponse: &route.DirectResponseAction{Status: 403}}})
	out.VirtualHosts = []*route.VirtualHost{vh}
	return out
}

// FixtureBoundaryOptions illustrates overwrite semantics, not token verification.
func FixtureBoundaryOptions() *core.HeaderValueOption {
	return &core.HeaderValueOption{Header: &coreHeader, Append: wrapperspb.Bool(false)}
}

var coreHeader = core.HeaderValue{Key: "x-tenant-id", Value: "tenant-a"}
```

#### `transport/snapshot.go`

```go
package transport

import (
	"fmt"
	cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	extauthz "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/ext_authz/v3"
	trans "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/grpc_json_transcoder/v3"
	lua "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"
	router "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/router/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	cachetypes "github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"net"
	"time"
)

func packed(m proto.Message) *anypb.Any {
	a, e := anypb.New(m)
	if e != nil {
		panic(e)
	}
	return a
}
func BuildSnapshot(version string, s Service) (*cache.Snapshot, error) {
	return BuildSnapshotAt(version, s, "127.0.0.1")
}

type AuthzEndpoint struct {
	Host string
	Port uint32
}

func BuildSnapshotAt(version string, s Service, listenerHost string) (*cache.Snapshot, error) {
	return BuildSnapshotWithAuthz(version, s, listenerHost, nil)
}
func BuildSnapshotWithAuthz(version string, s Service, listenerHost string, authz *AuthzEndpoint) (*cache.Snapshot, error) {
	if version == "" || len(s.Descriptor) == 0 {
		return nil, fmt.Errorf("version and descriptor required")
	}
	c := &cluster.Cluster{Name: "core", ConnectTimeout: durationpb.New(time.Second), ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_STATIC}, Http2ProtocolOptions: &core.Http2ProtocolOptions{}, LoadAssignment: &endpoint.ClusterLoadAssignment{ClusterName: "core", Endpoints: []*endpoint.LocalityLbEndpoints{{LbEndpoints: []*endpoint.LbEndpoint{{HostIdentifier: &endpoint.LbEndpoint_Endpoint{Endpoint: &endpoint.Endpoint{Address: &core.Address{Address: &core.Address_SocketAddress{SocketAddress: &core.SocketAddress{Address: s.Host, PortSpecifier: &core.SocketAddress_PortValue{PortValue: s.Port}}}}}}}}}}}}
	// Demo boundary: remove all client tenant values, assign a PUBLIC fixture identity.
	// Replace this filter with verified ext_authz before exposing any listener publicly.
	boundary := &lua.Lua{DefaultSourceCode: &core.DataSource{Specifier: &core.DataSource_InlineString{InlineString: `function envoy_on_request(h)
 h:headers():remove("x-tenant-id")
 h:headers():add("x-tenant-id", "tenant-a")
end`}}}
	transcoder := &trans.GrpcJsonTranscoder{DescriptorSet: &trans.GrpcJsonTranscoder_ProtoDescriptorBin{ProtoDescriptorBin: s.Descriptor}, Services: []string{s.ProtoService}, ConvertGrpcStatus: true, RequestValidationOptions: &trans.GrpcJsonTranscoder_RequestValidationOptions{RejectUnknownMethod: true, RejectUnknownQueryParameters: true}}
	manager := &hcm.HttpConnectionManager{StatPrefix: "course", CodecType: hcm.HttpConnectionManager_AUTO, RouteSpecifier: &hcm.HttpConnectionManager_RouteConfig{RouteConfig: TenantRoutes()}, HttpFilters: []*hcm.HttpFilter{
		{Name: "envoy.filters.http.lua", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: packed(boundary)}},
		{Name: "envoy.filters.http.grpc_json_transcoder", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: packed(transcoder)}},
		{Name: "envoy.filters.http.router", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: packed(&router.Router{})}},
	}}
	if net.ParseIP(s.Host) == nil {
		c.ClusterDiscoveryType = &cluster.Cluster_Type{Type: cluster.Cluster_STRICT_DNS}
	}
	clusters := []cachetypes.Resource{c}
	if authz != nil {
		if authz.Host == "" || authz.Port == 0 || authz.Port > 65535 {
			return nil, fmt.Errorf("invalid authz endpoint")
		}
		// Discard client assertion; the authorization server must supply the verified tenant.
		boundary.DefaultSourceCode = &core.DataSource{Specifier: &core.DataSource_InlineString{InlineString: `function envoy_on_request(h)
 h:headers():remove("x-tenant-id")
end`}}
		manager.HttpFilters[0].ConfigType = &hcm.HttpFilter_TypedConfig{TypedConfig: packed(boundary)}
		authorization := &extauthz.ExtAuthz{Services: &extauthz.ExtAuthz_GrpcService{GrpcService: &core.GrpcService{TargetSpecifier: &core.GrpcService_EnvoyGrpc_{EnvoyGrpc: &core.GrpcService_EnvoyGrpc{ClusterName: "authz"}}, Timeout: durationpb.New(2 * time.Second)}}, TransportApiVersion: core.ApiVersion_V3, FailureModeAllow: false, ClearRouteCache: true}
		filter := &hcm.HttpFilter{Name: "envoy.filters.http.ext_authz", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: packed(authorization)}}
		manager.HttpFilters = append(manager.HttpFilters[:1], append([]*hcm.HttpFilter{filter}, manager.HttpFilters[1:]...)...)
		ac := proto.Clone(c).(*cluster.Cluster)
		ac.Name = "authz"
		ac.LoadAssignment.ClusterName = "authz"
		address := ac.LoadAssignment.Endpoints[0].LbEndpoints[0].GetEndpoint().Address.GetSocketAddress()
		address.Address = authz.Host
		if net.ParseIP(authz.Host) == nil {
			ac.ClusterDiscoveryType = &cluster.Cluster_Type{Type: cluster.Cluster_STRICT_DNS}
		}
		address.PortSpecifier = &core.SocketAddress_PortValue{PortValue: authz.Port}
		if e := authorization.ValidateAll(); e != nil {
			return nil, e
		}
		if e := ac.ValidateAll(); e != nil {
			return nil, e
		}
		clusters = append(clusters, ac)
	}
	l := &listener.Listener{Name: "http", Address: &core.Address{Address: &core.Address_SocketAddress{SocketAddress: &core.SocketAddress{Address: listenerHost, PortSpecifier: &core.SocketAddress_PortValue{PortValue: 18080}}}}, FilterChains: []*listener.FilterChain{{Filters: []*listener.Filter{{Name: "envoy.filters.network.http_connection_manager", ConfigType: &listener.Filter_TypedConfig{TypedConfig: packed(manager)}}}}}}
	for _, v := range []interface{ ValidateAll() error }{c, l, manager, transcoder, TenantRoutes()} {
		if e := v.ValidateAll(); e != nil {
			return nil, e
		}
	}
	snapshot, e := cache.NewSnapshot(version, map[resource.Type][]cachetypes.Resource{resource.ClusterType: clusters, resource.ListenerType: {l}})
	if e != nil {
		return nil, e
	}
	if e = snapshot.Consistent(); e != nil {
		return nil, e
	}
	return snapshot, nil
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Codegen thật đã chạy với protoc 34.1 và plugins đã pin. Chưa chạy Envoy vì môi trường không có binary; xem checklist milestone trước khi ghi nhận HTTP end-to-end.

<!-- END SOLUTIONS -->

</details>
