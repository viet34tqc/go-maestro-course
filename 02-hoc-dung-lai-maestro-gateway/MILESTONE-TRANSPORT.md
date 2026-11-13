# Milestone transport — từ HTTP foundation đến Envoy và gRPC

> Mỗi session hiện gộp vào một BAI-HOC.md. Khi lấy source tổng hợp từ session, mở **7. Solutions** và chỉ chép các code blocks có tên file trong phần đó; không chép code mẫu hoặc starter của phần Exercises. Source nằm trực tiếp trong milestone hoặc snapshot thì chép theo hướng dẫn của chính tài liệu ấy.

[Buổi 024](sessions/024/BAI-HOC.md) · [Source đầy đủ](sessions/024/BAI-HOC.md#solutions) · [HTTP foundation trước đó](UNG-DUNG-HOAN-CHINH.md)

Bộ này là một assembly có source cụ thể. Hai profile có mục đích khác nhau: `transport` dùng Device fixture để kiểm dây nối; `transport-foundation` cài DeviceServer.Lookup bằng chính Service.Get, AO/CloudCheck adapters, cache và shared fetch của snapshot trước. Không ghép trực tiếp các solution độc lập 017–023 vào cùng package.

## Cây workspace và quyền sở hữu

Tạo ba thư mục ngang hàng: `foundation/`, `transport/`, `transport-foundation/`. Foundation được lưu đúng source tại UNG-DUNG-HOAN-CHINH.md; transport được lưu toàn bộ named code blocks ở sessions/024/BAI-HOC.md. Bridge bên dưới là source hoàn chỉnh, không phụ thuộc repository Maestro hoặc đường dẫn máy tác giả.

| Artifact | Nơi lưu | Trách nhiệm |
|---|---|---|
| Schema + public annotation schemas | transport/api/course.proto; transport/third_party/google/api | Field numbers, presence, GET annotation |
| Generated Go + descriptor | transport/pb; transport/api/course.pb | protoc tạo, không tự chép struct |
| Registration compiler | transport/transport/registry.go, snapshot.go, routes.go | Validate closure → xDS resources |
| Control process | transport/cmd/control/main.go | HTTP registration, SnapshotCache, ADS, shutdown |
| Backend fixture | transport/cmd/backend/main.go | Generated DeviceService, metadata interceptor, registration |
| Data plane bootstrap | transport/configs/envoy.yaml | Tìm ADS, nhận CDS/LDS |
| Bridge nghiệp vụ | transport-foundation/bridge.go | Service.Get → pb.Device; domain error → gRPC status |
| Backend có nghiệp vụ | transport-foundation/cmd/backend/main.go | Providers, scoped cache, Lookup injection, lifecycle |

| Port mặc định | Process | Cần kiểm gì |
|---|---|---|
| 18081, 18082 | foundation/cmd/fixtures | Hai schema upstream khác nhau |
| 19090 | backend gRPC | DeviceService.GetDevice đã đăng ký |
| 18001 | control HTTP | POST /register chấp nhận descriptor hợp lệ |
| 18000 | control ADS gRPC | Node course-envoy nhận resource đúng type |
| 18080 | Envoy business HTTP listener từ LDS | GET /v1/devices/{device_id} được chuyển mã |
| 19000 | Envoy admin loopback | config_dump, stats; không phải public API |
| 19091 | AuthZ gRPC ở chặng identity | Chỉ dùng khi AUTHZ_ENABLED=true |

Mặc định mọi listener của Go/Envoy ở loopback. Không có auth trên registration demo; không đưa endpoint này ra mạng công khai. Lua của profile transport xóa mọi x-tenant-id đầu vào rồi gắn tenant-a công khai. Đây là fixture identity để học đường đi, không xác minh người dùng. Process khác trên host vẫn có thể gọi backend trực tiếp; chặng identity phải bảo vệ hop bằng internal credential hoặc mTLS.

## Codegen và build thực sự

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

Chạy các lệnh trên từ thư mục `transport/`. Hợp đồng canonical là `course.v1.DeviceService/GetDevice`, request `{device_id, optional limit}`, response `{device_id, tenant_id, int64 revision, display_name, optional online}`. GET annotation là `/v1/devices/{device_id}`. Revision có ProtoJSON dạng string. Online vắng giữ trạng thái chưa biết; false giữ explicit false. Foundation không có revision nên bridge để mặc định và ProtoJSON thường lược field đó; không tạo số revision giả.

```sh
go build -o ./bin/control ./cmd/control
go build -o ./bin/backend ./cmd/backend
go test -mod=mod -race -count=1 ./...
```

## Profile transport: khởi động và kiểm chứng

Mở terminal riêng từ `transport/`, theo thứ tự:

```sh
./bin/control
```

```sh
./bin/backend
```

```sh
envoy --mode validate -c configs/envoy.yaml
envoy -c configs/envoy.yaml --log-level info
```

Lệnh validate kiểm bootstrap trước khi chạy; business LDS vẫn phải nhận từ control plane lúc runtime. Backend gửi descriptor qua POST /register rồi bắt đầu Serve; 201 registration chưa đồng nghĩa readiness. Control cấm trùng tên nên khi cần restart backend, dừng cả control và backend rồi chạy lại hai process đúng thứ tự. Demo chưa có lease/upsert/persistence.

```sh
curl -i http://127.0.0.1:18080/v1/devices/cpe-1
curl -i -H 'x-tenant-id: tenant-b' http://127.0.0.1:18080/v1/devices/cpe-1
curl -i 'http://127.0.0.1:18080/v1/devices/cpe-1?limit=-1'
curl -i -X POST -H 'Content-Type: application/json' -d '{}' http://127.0.0.1:18001/register
curl -s http://127.0.0.1:19000/config_dump
curl -s 'http://127.0.0.1:19000/stats?filter=update_rejected'
```

Hai GET đầu kỳ vọng 200 và tenantId tenant-a, kể cả client gửi tenant-b: fixture boundary ghi đè. Response fixture có deviceId cpe-1, revision string 9007199254740993. GET limit âm kỳ vọng HTTP 400 từ InvalidArgument; POST registration rỗng kỳ vọng 400. Nếu phiên bản Envoy trả khác, giữ response/log làm bằng chứng rồi sửa contract hoặc cấu hình có giải thích; không đổi assertion thành luôn pass.

Control log các DiscoveryRequest có nonce. Với ACK, error_detail rỗng; với NACK, accepted version có thể giữ version trước còn nonce chỉ response bị từ chối. Kiểm riêng CDS và LDS. Envoy config_dump phải có listener http và cluster core; check này không tự chứng minh provider thành công. Dừng backend rồi GET một lần để kiểm failure HTTP không phải 200; tùy connection state sẽ thấy Unavailable/503. Dừng control sau khi Envoy đã nhận cấu hình có thể vẫn gửi request bằng last accepted snapshot: control plane không nằm trên mỗi request.

## Cấu hình container và identity được source hỗ trợ

| Biến | Mặc định | Profile container ví dụ |
|---|---|---|
| XDS_ADDR | 127.0.0.1:18000 | 0.0.0.0:18000 |
| REGISTRATION_ADDR | 127.0.0.1:18001 | 0.0.0.0:18001, chỉ network nội bộ |
| LISTENER_HOST | 127.0.0.1 | 0.0.0.0 |
| GRPC_ADDR | 127.0.0.1:19090 | 0.0.0.0:19090 |
| BACKEND_HOST | 127.0.0.1 | backend, cùng giá trị ở control/backend |
| BACKEND_PORT | 19090 | 19090 |
| CONTROL_REGISTER_URL | http://127.0.0.1:18001/register | http://control:18001/register |
| DESCRIPTOR_PATH | api/course.pb | /app/api/course.pb |
| AUTHZ_ENABLED | false | true ở chặng identity |
| AUTHZ_HOST / AUTHZ_PORT | 127.0.0.1 / 19091 | identity / 19091 |

`configs/envoy.container.yaml` có xDS cluster STRICT_DNS trỏ control:18000. Generated business cluster chọn STATIC cho IP và STRICT_DNS cho hostname. Dùng tên network đúng với Compose/Kubernetes; đổi bootstrap file không tự đổi địa chỉ process Go. Backend HTTP fixtures của bridge dùng AO_URL/CC_URL nên cũng phải đổi khi tách container.

Khi AUTHZ_ENABLED=true, control gọi BuildSnapshotWithAuthz để tạo HTTP/2 cluster authz và filter chain thực sự: Lua chỉ xóa tenant header do client gửi → ext_authz gRPC V3 → transcoder → router. ext_authz fail closed và clear route cache; AuthZ phải trả tenant header đã xác minh với overwrite semantics. Chặng 032 phải đồng thời thêm TrustedUnary vào backend, vì bật AuthZ ở Envoy không bảo vệ caller đi vòng tới gRPC. Filter này không được cài bằng cách thêm static listener cạnh dynamic listener; nguồn LDS nằm trong snapshot builder. Test cấu trúc filter order đã chạy, còn deployment có Authorizer thật phải được kiểm trong milestone identity.

## Profile tích lũy: giữ Service.Get, adapters và cache của foundation

Lưu các file sau vào `transport-foundation/`. Go module có hai local replace sang thư mục ngang hàng; đây là dependency local rõ ràng của workspace học, không phải import repository private. Foundation source đã có đầy đủ trong snapshot chặng trước. Không chạy backend fixture và bridge backend cùng lúc vì cả hai dùng 19090 và tên core.

### `bridge.go`

```go
package bridge

import (
	"context"
	"errors"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Lookup(s *gateway.Service) func(context.Context, string, string) (*pb.Device, error) {
	return func(ctx context.Context, id, tenant string) (*pb.Device, error) {
		d, e := s.Get(ctx, tenant, id)
		if e != nil {
			code := codes.Unavailable
			switch {
			case errors.Is(e, gateway.ErrNotFound):
				code = codes.NotFound
			case errors.Is(e, gateway.ErrInvalid):
				code = codes.InvalidArgument
			case errors.Is(e, context.Canceled):
				code = codes.Canceled
			case errors.Is(e, context.DeadlineExceeded):
				code = codes.DeadlineExceeded
			}
			return nil, status.Error(code, "device lookup failed")
		}
		out := &pb.Device{DeviceId: d.ID, TenantId: tenant, DisplayName: d.Name}
		if d.Online != nil {
			v := *d.Online
			out.Online = &v
		}
		// Foundation has no revision: keep default, do not invent a value.
		return out, nil
	}
}
```

### `bridge_test.go`

```go
package bridge

import (
	"context"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	transport "example.com/learn/maestro-transport/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

type provider struct {
	calls atomic.Int32
	known bool
}

func (p *provider) Fetch(ctx context.Context, id string) (gateway.Device, error) {
	p.calls.Add(1)
	d := gateway.Device{ID: id, Name: "fixture"}
	if p.known {
		f := false
		d.Online = &f
	}
	return d, nil
}
func TestFoundationLookup(t *testing.T) {
	a, b := &provider{known: true}, &provider{}
	s, e := gateway.NewService(context.Background(), map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao", Provider: a}, "tenant-b": {ProviderID: "cc", Provider: b}}, gateway.Config{TTL: time.Minute, FetchTimeout: time.Second, MaxEntries: 8})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	lookup := Lookup(s)
	x, e := lookup(context.Background(), "x", "tenant-a")
	if e != nil || x.Online == nil || *x.Online {
		t.Fatal(x, e)
	}
	*x.Online = true
	x, e = lookup(context.Background(), "x", "tenant-a")
	if e != nil || x.Online == nil || *x.Online || a.calls.Load() != 1 {
		t.Fatal("presence/cache/alias", x, e)
	}
	y, e := lookup(context.Background(), "x", "tenant-b")
	if e != nil || y.Online != nil || y.TenantId != "tenant-b" || b.calls.Load() != 1 {
		t.Fatal(y, e)
	}
}

func TestGRPCToFoundation(t *testing.T) {
	p := &provider{known: true}
	s, e := gateway.NewService(context.Background(), map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao", Provider: p}}, gateway.Config{TTL: time.Minute, FetchTimeout: time.Second, MaxEntries: 8})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	l := bufconn.Listen(1 << 20)
	gs := grpc.NewServer(grpc.UnaryInterceptor(transport.TenantFromTrustedMetadata))
	pb.RegisterDeviceServiceServer(gs, transport.DeviceServer{Lookup: Lookup(s)})
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	c, e := grpc.NewClient("passthrough:///bridge", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a"))
	result, e := pb.NewDeviceServiceClient(c).GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: "x"})
	if e != nil || result.DisplayName != "fixture" || result.Online == nil || *result.Online {
		t.Fatal(result, e)
	}
}
```

### `cmd/backend/main.go`

```go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	bridge "example.com/learn/transport-foundation"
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
	httpTransport := http.DefaultTransport.(*http.Transport).Clone()
	httpTransport.ResponseHeaderTimeout = time.Second
	defer httpTransport.CloseIdleConnections()
	client := &http.Client{Transport: httpTransport, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ao, e := gateway.NewHTTPProvider(transport.Env("AO_URL", "http://127.0.0.1:18081"), client, "ao")
	if e != nil {
		return e
	}
	cc, e := gateway.NewHTTPProvider(transport.Env("CC_URL", "http://127.0.0.1:18082"), client, "cc")
	if e != nil {
		return e
	}
	svc, e := gateway.NewService(ctx, map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: ao}, "tenant-b": {ProviderID: "cc-account-b", Provider: cc}}, gateway.Config{TTL: time.Second, FetchTimeout: 2 * time.Second, MaxEntries: 256})
	if e != nil {
		return e
	}
	defer svc.Close()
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
	pb.RegisterDeviceServiceServer(s, transport.DeviceServer{Lookup: bridge.Lookup(svc)})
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

### `go.mod`

```text
module example.com/learn/transport-foundation

go 1.25.0

require (
	example.com/learn/maestro-gateway v0.0.0
	example.com/learn/maestro-transport v0.0.0
	google.golang.org/grpc v1.83.2
)

require (
	cel.dev/expr v0.25.2 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/envoyproxy/go-control-plane v0.14.0 // indirect
	github.com/envoyproxy/go-control-plane/envoy v1.37.0 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace example.com/learn/maestro-gateway => ../foundation

replace example.com/learn/maestro-transport => ../transport
```


Chạy bridge tests từ `transport-foundation/` sau khi đã codegen `transport/`:

```sh
go mod download
go test -mod=mod -race -count=1 ./...
```

Mở fixtures từ `foundation/`:

```sh
go run ./cmd/fixtures
```

Mở control từ `transport/` như profile trên. Sau đó từ `transport-foundation/`:

```sh
AO_URL=http://127.0.0.1:18081 CC_URL=http://127.0.0.1:18082 DESCRIPTOR_PATH=../transport/api/course.pb go run ./cmd/backend
```

Mở Envoy từ `transport/`, rồi gọi GET /v1/devices/x. Với fixture boundary tenant-a, response kỳ vọng displayName AO fixture và online false. Không còn revision giả. Để kiểm tenant-b ở tầng gRPC, test bridge dùng hai tenant và asserts unknown online; test không tự nhận đã đi xuyên Envoy cho tenant-b vì fixture Lua luôn gắn tenant-a. Chặng identity thay fixture bằng principal xác minh và test cả hai session qua HTTP.

Bridge gọi cùng Service.Get nên giữ tenant/provider/device cache key, shared fetch và cancellation semantics. DeviceServer chịu validation request và chuyển status; bridge chịu domain→protobuf mapping, clone con trỏ Online. Service.Close được gọi sau Run trả về; process không bỏ service work sống sau khi tắt transport. Đây là nối source có kiểm tra thực, không viết lại handler trả JSON giống tên.

## Bảng bằng chứng và failure checks

| Mức | Đã kiểm lúc biên soạn | Chưa suy ra |
|---|---|---|
| Codegen | protoc 34.1 + plugins pin, Go message/stub + descriptor closure tạo thật | Không tự chứng minh server chạy |
| Go contracts | Tám lab race tests, registry alias/dependency lỗi, YAML negative cases | Không validate toàn bộ Envoy YAML bằng Go validator |
| gRPC | generated clients/servers qua bufconn, missing/duplicate metadata, status/deadline | Không TLS/mTLS hoặc trust của network |
| xDS | SnapshotCache + real ADS stream, v1 ACK/v2 NACK mô phỏng, LDS filter structure | Không phải Envoy ACK hoặc NACK thực |
| Foundation bridge | Service.Get cache/presence/tenant tests và gRPC→Lookup→Service.Get | Không phải HTTP xuyên Envoy hoặc AO thật |
| Process/runtime | Có source, port/env ledger và lệnh chạy/failure checks | Chưa chạy Envoy vì không có binary; chưa triển khai Compose/Kubernetes |

Tự đánh dấu từng bước sau khi chạy máy mình: thiếu descriptor phải khiến backend startup fail; descriptor thiếu imports phải registration fail; node sai phải không nhận snapshot; port backend sai phải không trả 200; missing/duplicate trusted metadata phải Unauthenticated ở gRPC; invalid limit phải InvalidArgument; forged HTTP tenant phải bị overwrite fixture hoặc bị policy identity từ chối. Chỉ ghi HTTP→Envoy→gRPC pass khi đã có response và control/Envoy logs tương ứng. Không gọi NACK mô phỏng là kiểm validator của Envoy.
