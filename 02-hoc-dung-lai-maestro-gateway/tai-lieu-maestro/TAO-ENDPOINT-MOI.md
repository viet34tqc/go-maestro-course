# Tạo API endpoint mới theo cấu trúc module DDD

[Mục lục bản dịch](README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md)

Nguồn: [endpoint_creation.md](/home/viet/apps/maestro-api-gateway/docs/endpoint_creation.md). Dịch và biên tập ngày **25/11/2026**, theo checkout `420b7654`. Tên API, identifier và code minh họa được giữ để đối chiếu source; các đoạn code rời cần ghép đúng package và dependencies khi thực hành.

Bản dịch giữ code ví dụ của nguồn, bổ sung quy tắc đồng bộ route hiện tại ở cuối bài và đổi tenant YAML sang `providers`. Các ví dụ không tự tạo endpoint mới trong repository sản phẩm.

Hướng dẫn thêm endpoint vào module `broadband`. Code được tách theo trách nhiệm tại `internal/domain`, `internal/adapters` và `internal/handlers`.

Ví dụ xuyên suốt là chức năng `search`, đường dẫn `/broadband/v2/search`.

---

## Cấu trúc thư mục của chức năng

Interface domain, adapter và handler được tách riêng để việc chọn provider theo tenant tập trung ở router.

```
internal/
├── domain/<feature>/
│   ├── entity.go        ← Model và query độc lập với provider
│   └── repository.go    ← Interface nhỏ theo capability
├── adapters/<provider>/
│   └── <feature>.go     ← Implementation của provider, gọi pkg/extapi
└── handlers/<feature>/
    └── handler.go       ← Handler gRPC, chọn provider qua tenant router
```

---

## Bước 1: Định nghĩa contract Protobuf

Có hai cách tạo file `.proto`.

---

### Cách A: viết trực tiếp

Thêm RPC và message vào `modules/core/broadband/pb/<feature>.proto`.

```proto
syntax = "proto3";
package broadband;
option go_package = "./pb";

import "google/api/annotations.proto";
service SearchService {
  rpc Search(SearchRequest) returns (SearchResponse) {
    option (google.api.http) = { get: "/broadband/v2/search" };
  }
}

message SearchRequest {
  optional string q = 1;
  optional int64 page = 2;
  optional int64 size = 3;
}

message SearchResponse {
  repeated SearchCustomer customers = 1;
}

message SearchCustomer {
  string id = 1;
  string type = 2;
  string label = 3;
  repeated SearchCpe cpes = 4;
}

message SearchCpe {
  string id = 1;
  string type = 2;
  string label = 3;
  optional string device_type = 4;
}
```

---

### Cách B: sinh bản khung từ OpenAPI YAML

Nếu đã có OpenAPI tại `apiSpecs/src/paths/<module>/<version>/<feature>.yaml`, dùng `gen-proto-from-yaml.sh` để tạo bản khung. Chạy từ thư mục gốc repository Maestro:

```sh
./scripts/gen-proto-from-yaml.sh \
  --yaml    apiSpecs/src/paths/broadband/v2/search.yaml \
  --out     modules/core/broadband/pb/search.proto \
  --package broadband \
  --service SearchService
```

Script hỗ trợ một phần công việc; luôn review kết quả sinh ra:

- Suy ra tên RPC từ `operationId`.
- Chuyển kiểu OpenAPI sang scalar protobuf; nhận dạng timestamp để dùng `int64`.
- Tạo `message` cho object inline và phần tử mảng dạng object.
- Chỉ thêm import cần dùng như `struct.proto`.

**Các hạn chế phải kiểm tra sau khi sinh:**

- Phần tử mảng lồng không xác định được có thể thành `repeated string`; cần sửa sang message phù hợp.
- Field `type: number` là số nguyên có thể thành `double`; cần chọn lại kiểu theo contract.
- Tên RPC lấy từ phần cuối `operationId`, ví dụ `broadband_search` thành `Search`; sửa tên khi cần cho rõ nghĩa.

---

### Sinh lại code Go từ `.proto`

Sau mỗi thay đổi proto, sinh lại bindings Go. Dùng một trong các lệnh bên dưới theo module cần cập nhật:

```sh
# Chọn một lệnh make phù hợp:
make gen-pb
make gen-pb PROTO_DIR=modules/core/broadband/pb
make gen-pb PROTO_DIR=modules/core/access/pb

# Hoặc gọi protoc trực tiếp:
protoc --proto_path=. \
       --proto_path=third_party \
       --include_imports \
       --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       modules/core/broadband/pb/*.proto
```

---

## Bước 2: Định nghĩa tầng domain

Tạo hai file trong `internal/domain/<feature>/`.

**`entity.go`:** model dữ liệu độc lập với provider:

```go
package search

type SearchItem struct {
    ID    string
    Type  string
    Label string
    CPEs  []SearchCPE
}

type SearchCPE struct {
    ID         string
    Type       string
    Label      string
    DeviceType string
}

type SearchResult struct {
    Customers []SearchItem
}
```

**`repository.go`:** interface mà adapter phải triển khai:

```go
package search

import "context"

type SearchQuery struct {
    Q    string
    Page *int64
    Size *int64
}

type SearchRepo interface {
    Search(ctx context.Context, query SearchQuery) (*SearchResult, error)
}
```

Mỗi capability có một interface nhỏ. Handler lấy interface qua router; adapter chỉ triển khai capability mà provider hỗ trợ thật.

---

## Bước 3: Triển khai adapter provider

Tạo hoặc cập nhật file trong `internal/adapters/<provider>/`. Adapter:

- Giữ client từ `pkg/extapi/<provider>/`.
- Triển khai repository interface của domain.
- Chuyển response provider sang model domain.
- Cung cấp `ID() string` để đăng ký với router.

```go
package ao

import (
    "context"
    "sort"

    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/broadband/internal/domain/search"
    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/extapi/ao"
)

type adapter struct {
    id     string
    client *ao.Client
}

type AdapterService interface {
    ID() string
    search.SearchRepo
}

func NewAOAdapter(id string, client *ao.Client) AdapterService {
    return &adapter{id: id, client: client}
}

func (a *adapter) ID() string {
    return a.id
}

func (a *adapter) Search(ctx context.Context, query search.SearchQuery) (*search.SearchResult, error) {
    res, err := a.client.GetProvisionedDevices(ctx, query.Q)
    if err != nil {
        return nil, err
    }

    lines := make([]search.SearchItem, 0, len(res.Results))
    var devices []search.SearchItem

    for _, r := range res.Results {
        customerName := ""
        if r.CustomerName != nil {
            customerName = *r.CustomerName
        }
        lines = append(lines, search.SearchItem{ID: r.CustomerID, Type: "customer", Label: customerName})
        for _, d := range r.Devices {
            devices = append(devices, search.SearchItem{ID: d.DeviceUniqueID, Type: "cpe", Label: d.SerialNumber})
        }
    }
    sort.Slice(devices, func(i, j int) bool { return devices[i].ID < devices[j].ID })

    return &search.SearchResult{Customers: append(lines, devices...)}, nil
}
```

Triển khai tương tự ở các provider có hỗ trợ, ví dụ `adapters/cc/search.go`. Không thêm method giả chỉ để thỏa interface. Router trả `tenant.ErrCapabilityNotSupported` nếu provider được chọn không hỗ trợ capability của endpoint.

---

## Bước 4: Chọn provider trong handler gRPC

Tạo `internal/handlers/<feature>/handler.go`. Handler:

- Đọc tenant ID đã xác minh từ metadata gRPC.
- Yêu cầu router cung cấp capability domain cần dùng.
- Gọi adapter đã chọn.
- Chuyển kết quả domain sang protobuf response.

```go
package search

import (
    "context"
    "strings"

    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/broadband/internal/domain/search"
    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/broadband/pb"
    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/tenant"
    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/utils"
    "go.opentelemetry.io/otel/trace"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Handler struct {
    pb.UnimplementedSearchServiceServer
    routers *tenant.Router
    tracer trace.Tracer
}

func NewHandler(tracer trace.Tracer, routers *tenant.Router) *Handler {
    return &Handler{tracer: tracer, routers: routers}
}

func (h *Handler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
    ctx, span := h.tracer.Start(ctx, "Search")
    defer span.End()

    tenantID := utils.TenantFromCtx(ctx)
    if tenantID == "" {
        return nil, status.Error(codes.InvalidArgument, "x-tenant-id header is required")
    }

    provider, err := tenant.ResolveAsFromRouter[search.SearchRepo](h.routers, tenantID)
    if err != nil {
        return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
    }

    result, err := provider.Search(ctx, search.SearchQuery{
        Q: strings.TrimSpace(req.GetQ()),
    })
    if err != nil {
        return nil, status.Errorf(codes.Internal, "search failed: %v", err)
    }

    if result == nil {
        return &pb.SearchResponse{}, nil
    }

    return &pb.SearchResponse{
        Customers: searchItemsToPb(result.Customers),
    }, nil
}
```

Không rẽ nhánh theo tenant ID trong handler. Handler chỉ cần tenant ID và capability interface. Router thực hiện `tenantID -> provider name -> registered adapter -> requested interface`. Đọc metadata không thay thế backend guard kiểm tra identity/decision.

---

## Bước 5: Đăng ký handler

Đăng ký service gRPC mới trong `internal/handlers/handlers.go`, truyền router dùng chung vào handler:

```go
import (
    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/broadband/internal/handlers/search"
)

func Register(tracer trace.Tracer, sv *grpc.Server, r *tenant.Router) {
    pb.RegisterSearchServiceServer(sv, search.NewHandler(tracer, r))
}
```

---

## Bước 6: Đăng ký adapter khi khởi động

Adapter được tạo một lần trong `cmd/server/main.go` và đăng ký với router:

```go
func configDynamicRouters(ctx context.Context, cfg config.Config) (*tenant.Router, error) {
    reg, err := tenant.LoadRegistry(cfg.TenantConfigPath)
    if err != nil {
        return nil, fmt.Errorf("load tenant registry: %w", err)
    }

    routers, err := tenant.NewRouter(reg)
    if err != nil {
        return nil, fmt.Errorf("create dynamic routers: %w", err)
    }

    aoClient, err := ao.NewAOClient(ctx)
    if err != nil {
        return nil, fmt.Errorf("create new ao client: %w", err)
    }
    if err := routers.Register(adapterAO.NewAOAdapter(config2.ProviderAO, aoClient)); err != nil {
        return nil, fmt.Errorf("register ao router: %w", err)
    }

    return routers, nil
}
```

Với provider đã có, đảm bảo adapter triển khai interface mới. Với provider mới, thêm cấu hình client, tạo package adapter và đăng ký trước khi đăng ký handler.

Provider ID nằm trong `modules/core/pkg/config/constants.go` và phải khớp danh sách `providers` trong tenant YAML.

---

## Bước 7: Cập nhật định tuyến tenant

Cấu hình nằm ở `modules/core/pkg/resources/tenant.yaml`. Image mang file tại `/app/resources/tenant.yaml` và cấu hình `BROADBAND_TENANT_CONFIG` cùng các biến `*_TENANT_CONFIG` tương ứng. Kiểm tra Dockerfile và cấu hình service khi đổi đường dẫn.

```yaml
tenants:
  - name: BSPD
    id: bspd
    providers: [ao]

  - name: DT
    id: dt
    providers: [cc]
```

Các quy tắc:

- `id` phải khớp tenant đã xác minh được chuyển vào metadata `x-tenant-id`.
- Mỗi phần tử `providers` phải khớp ID adapter đã đăng ký, ví dụ `ao` hoặc `cc`.
- Nếu provider đích đã đăng ký và hỗ trợ capability, đổi provider của tenant có thể chỉ cần sửa YAML; cần nạp hoặc triển khai lại cấu hình theo cơ chế đang dùng.
- Không thêm `switch` theo tenant trong handler hoặc service.

---

## Bước 8: Cập nhật OpenAPI

Thêm contract vào `apiSpecs/src/paths/<module>/<version>/<feature>.yaml`. Khối dưới minh họa schema; operation thật còn cần `operationId`, security và đăng ký vào cây OpenAPI của dự án:

```yaml
paths:
  /broadband/v2/search:
    get:
      tags: [broadband-search]
      summary: Search broadband resources
      parameters:
        - name: q
          in: query
          schema:
            type: string
      responses:
        "200":
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  customers:
                    type: array
                    items:
                      type: object
                      properties:
                        id: { type: string }
                        type: { type: string }
                        label: { type: string }
                        cpes:
                          type: array
                          items:
                            type: object
                            properties:
                              id: { type: string }
                              type: { type: string }
                              label: { type: string }
                              device_type: { type: string }
```

---

## Chọn mã HTTP thành công

Handler gRPC unary có thể chọn mã HTTP thành công qua
`utils.SetHTTPResponse(ctx, statusCode)`:

```go
import (
    "net/http"

    "gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/utils"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// After the operation succeeds, before returning the protobuf response:
if err := utils.SetHTTPResponse(ctx, http.StatusAccepted); err != nil {
    return nil, status.Error(codes.Internal, "Failed to set HTTP response status")
}
return response, nil
```

Dùng `http.StatusCreated` cho 201, `http.StatusAccepted` cho 202 hoặc
`http.StatusNoContent` cho 204. Gọi trên context của RPC trước khi gửi header.
Không gọi helper hoặc dùng status `0` thì giữ mã mặc định.
Cơ chế chọn status chấp nhận 200–299. Khi thao tác lỗi, trả gRPC status error
phù hợp.

Message trả về thuộc field của protobuf response. Envoy chuyển
body đó sang JSON; helper không thay đổi field. Với lỗi, dùng trực tiếp
`status.Error(code, message)`:

```go
return nil, status.Error(codes.NotFound, "CPE not found")
```

Helper chỉ đặt response metadata `x-http-code`. Hook response chung của Envoy
áp mã HTTP cho response thành công và loại header nội bộ này.
Endpoint mới dùng helper không cần bổ sung logic status riêng trong
`snapshot.go`. Native gRPC vẫn giữ HTTP 200, body và
ngữ nghĩa lỗi gRPC. Lỗi HTTP giữ cách ánh xạ gRPC thông thường. HTTP 204 và 205
không có body. Phải mô tả mã thành công đã chọn trong
OpenAPI của endpoint.

## Điều phối action của thiết bị

Bốn action được hỗ trợ dùng chung HTTP binding:
`POST /broadband/v2/devices/{deviceId}/actions/{action}` của
`CpeActions.RunDeviceAction`. Handler chọn `ping-pong`, `reboot`,
`factory-reset` hoặc `ip-ping`; tên không biết trả gRPC `NotFound`, được ánh xạ
sang HTTP 404. Lua của Envoy không giữ whitelist action.

Dispatcher dùng lại chọn provider, validation và ánh xạ lỗi hiện có.
Nó trả protobuf `Struct` chứa các field JSON response của từng action,
bao gồm message, và giữ cách transcoder xuất field mặc định,
mã hóa số nguyên 64 bit. IP ping dùng `SetHTTPResponse` để trả HTTP 202;
ba action còn lại giữ HTTP 200. Request IP ping có kiểu rõ ràng để giữ
validation `targetIp`. Poll job có GET binding riêng.

Bốn operation OpenAPI cụ thể vẫn phục vụ tài liệu và MCP.
Các method action native gRPC cũ vẫn được đăng ký, không có HTTP
binding, để giữ tương thích.

## Bảng trách nhiệm

| Tầng | Vị trí trong repository Maestro | Trách nhiệm |
| --- | --- | --- |
| Contract proto | `pb/<feature>.proto` | HTTP binding, hình dạng request/response |
| Domain | `internal/domain/<feature>/` | Model và capability interface độc lập provider |
| Adapter | `internal/adapters/<provider>/` | Gọi `pkg/extapi`, chuyển dữ liệu sang domain |
| Handler | `internal/handlers/<feature>/` | Đọc tenant, lấy capability, chuyển protobuf/domain |
| Lắp router khi startup | `cmd/server/main.go` | Nạp tenant registry, đăng ký adapter |
| Cấu hình tenant | `modules/core/pkg/resources/tenant.yaml` | Ánh xạ tenant sang danh sách provider |
| Contract API | `apiSpecs/src/paths/<module>/<version>/<feature>.yaml` | Tài liệu Scalar/OpenAPI và đầu vào cho công cụ |

Đọc thêm [tenant và provider](TENANT-VA-PROVIDER.md). Tham chiếu `docs/DYNAMIC_ROUTER.md` trong bản nguồn không tồn tại ở checkout được đối chiếu nên được thay bằng bài này.

## Bước 9: Đồng bộ route và chính sách truy cập

Theo hướng dẫn hiện tại của repository Maestro, khi thêm/xóa/đổi method, public path, `operationId`, security, phân loại mutation hoặc serving RPC của endpoint, cập nhật cùng lúc:

- `gateway/route-manifest.yaml`: danh tính route, class, principal type và method phục vụ.
- `gateway/rule-seed.default.yaml`: rule seed mặc định phù hợp contract.

Business route mới mặc định cho `allowed_principal_types: [user, service-key]`; giữ các chính sách security được chỉ định rõ. Khi dùng Codex tại repository sản phẩm, áp dụng skill `sync-scalar-gateway-route-policies` theo `AGENTS.md`. Chỉnh mô tả, ví dụ hoặc schema mà không đổi danh tính route/quyền truy cập không yêu cầu đồng bộ này.

Đồng bộ rule seed không đồng nghĩa tự cấp thêm quyền cho role trong database. Cần kiểm tra class của route và policy tenant đang chạy. Xem [nguyên tắc RBAC v2](RBAC-V2-NGUYEN-TAC.md).

## Bước 10: Kiểm tra từ contract tới request

Kiểm tra contract OpenAPI/proto khớp nhau, code Go đã sinh lại, handler và descriptor đã đăng ký, adapter hỗ trợ capability và tenant chọn đúng provider. Chạy kiểm tra inventory route và rule file theo hướng dẫn của repository; sau đó kiểm tra các trường hợp được phép, bị từ chối và tenant không được hỗ trợ. Chỉ sau khi đã chạy qua Envoy mới kết luận đường HTTP hoạt động; unit test handler không chứng minh xDS/transcoding đã sẵn sàng.
