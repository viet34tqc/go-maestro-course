# Gọi API bên ngoài và gộp dữ liệu

[Mục lục bản dịch](README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md)

Nguồn: [external_api_aggregation.md](/home/viet/apps/maestro-api-gateway/docs/external_api_aggregation.md). Dịch và biên tập ngày **25/11/2026**, theo checkout `420b7654`. Tên API, identifier và code minh họa được giữ để đối chiếu source; các đoạn code rời cần ghép đúng package và dependencies khi thực hành.

Các ví dụ là đoạn trích hướng dẫn của tài liệu nguồn, không phải toàn bộ implementation search hiện tại. Khi thêm route thật, cần đồng bộ manifest và rule seed như [bài tạo endpoint](TAO-ENDPOINT-MOI.md).

Hướng dẫn tạo endpoint gọi API bên ngoài, gộp kết quả và chuyển sang model domain. Ví dụ xuyên suốt là `/broadband/v2/search`, với hai cách triển khai cho CloudCheck và AO. Đây là hai provider thay thế theo cấu hình tenant; ví dụ không có nghĩa mọi request search đều gọi cả hai.

---

## Tổng quan kiến trúc

```
Request từ client
     │
     ▼
Envoy Gateway  (chuyển HTTP → gRPC)
     │
     ▼
gRPC Handler   (handler.go)
     │
     ▼
tenant.Router  (tenant ID → adapter provider)
     │
     ├──► CCAdapter  (internal/adapters/cc/search.go) ──► pkg/extapi/cloudcheck
     └──► AOAdapter  (internal/adapters/ao/search.go) ──► pkg/extapi/ao
```

Client gọi API ngoài nằm trong `modules/core/pkg/extapi/<provider>/`. Adapter chuyển response của provider thành model domain. Handler chọn capability qua `modules/core/pkg/tenant`, gọi adapter rồi chuyển kết quả domain sang protobuf.

---

## Bước 1: Thêm method vào client API bên ngoài

Thêm method vào client tại `modules/core/pkg/extapi/<provider>/`.

**Ví dụ CloudCheck** (`pkg/extapi/cloudcheck/search.go`):

Khi API ngoài cần **header riêng** ngoài `Authorization`, dùng `FetchWithHeaders`. Method này dùng cùng cơ chế kiểm tra, cache token và refresh khi gặp 401 như `Fetch`; không cần tự quản lý token tại handler.

```go
type searchDevicesResponse struct {
    Data []map[string]any `json:"data"`
}

// SearchDevices calls GET /api/v2/search/devices with search params as headers.
func (c *Client) SearchDevices(ctx context.Context, q string) ([]map[string]any, error) {
    var out searchDevicesResponse
    err := c.FetchWithHeaders(ctx, http.MethodGet, "/api/v2/search/devices",
        map[string]string{
            "genericId":  q,
            "sortFields": "lastUploadTimestamp",
            "limit":      "100",
        },
        nil, &out,
    )
    if err != nil {
        return nil, err
    }
    return out.Data, nil
}
```

`FetchWithHeaders` được định nghĩa trong `pkg/extapi/cloudcheck/fetch.go`, cùng với `Fetch`. Dùng `Fetch` khi không cần thêm header; dùng `FetchWithHeaders` khi cần header ngoài `Authorization`.

**Ví dụ AO** (`pkg/extapi/ao/search.go`):
```go
type ProvisionedDevice struct {
    DeviceUniqueID string  `json:"deviceUniqueId"`
    SerialNumber   string  `json:"serialNumber"`
}

type ProvisionedResult struct {
    CustomerID   string              `json:"customerId"`
    CustomerName *string             `json:"customerName"`
    Devices      []ProvisionedDevice `json:"devices"`
}

type ProvisionedResponse struct {
    Results []ProvisionedResult `json:"results"`
    Total   int                 `json:"total"`
}

// GetProvisionedDevices calls GET /device-service/device/provisioned?customerId=<q>.
func (c *Client) GetProvisionedDevices(ctx context.Context, customerID string) (*ProvisionedResponse, error) {
    path := "/device-service/device/provisioned?customerId=" + url.QueryEscape(customerID)
    var out ProvisionedResponse
    if err := c.base.Get(ctx, path, &out); err != nil {
        return nil, err
    }
    return &out, nil
}
```

> **Tìm hiểu cấu trúc response:** với fixture học tập, có thể decode vào `json.RawMessage` để kiểm tra cấu trúc rồi thay bằng struct có kiểu rõ ràng. Đoạn log dưới đây là ví dụ quan sát fixture, không phải yêu cầu bật log toàn bộ response trong môi trường thật.
> ```go
> var raw json.RawMessage
> if err := c.base.Get(ctx, path, &raw); err != nil {
>     return nil, err
> }
> slog.InfoContext(ctx, "raw response", "data", string(raw))
> ```

---

## Bước 2: Định nghĩa model domain

Định nghĩa dữ liệu của chức năng trong `internal/domain/<feature>/entity.go`. Model không phụ thuộc schema riêng của provider.

```go
// entity.go
type SearchQuery struct {
    Q    string
    Page *int64
    Size *int64
}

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

Định nghĩa repository interface trong `internal/domain/<feature>/repository.go`:

```go
// repository.go
type SearchRepo interface {
    Search(ctx context.Context, query SearchQuery) (*SearchResult, error)
}
```

---

## Bước 3: Triển khai adapter và logic gộp dữ liệu

Adapter triển khai repository interface, gọi client API ngoài và chuyển dữ liệu sang domain. Logic gộp dữ liệu riêng của provider nằm tại đây; gộp nhiều provider ở cấp BFF là một trường hợp riêng.

File: `internal/adapters/<provider>/<feature>.go`.

**Adapter CloudCheck:** loại các line trùng nhau trong danh sách device phẳng, rồi chuyển các device:
```go
func (a *adapter) Search(ctx context.Context, query search.SearchQuery) (*search.SearchResult, error) {
    raw, err := a.client.SearchDevices(ctx, query.Q)
    if err != nil {
        return nil, err
    }

    seenLines := make(map[string]struct{})
    lineIDs := make([]string, 0, len(raw))
    for _, e := range raw {
        lineID, _ := e["lineId"].(string)
        if _, exists := seenLines[lineID]; !exists {
            seenLines[lineID] = struct{}{}
            lineIDs = append(lineIDs, lineID)
        }
    }
    sort.Strings(lineIDs)

    devicesByLine := make(map[string][]search.SearchCPE, len(lineIDs))
    for _, e := range raw {
        lineID, _ := e["lineId"].(string)
        devicesByLine[lineID] = append(devicesByLine[lineID], ccDeviceToSearchCPE(e))
    }

    items := make([]search.SearchItem, 0, len(lineIDs))
    for _, id := range lineIDs {
        cpes := devicesByLine[id]
        sort.Slice(cpes, func(i, j int) bool { return cpes[i].ID < cpes[j].ID })
        items = append(items, search.SearchItem{ID: id, Type: "customer", Label: id, CPEs: cpes})
    }

    return &search.SearchResult{Customers: items}, nil
}
```

**Adapter AO:** chuyển cấu trúc lồng `results[].devices[]`:
```go
func (a *adapter) Search(ctx context.Context, query search.SearchQuery) (*search.SearchResult, error) {
    res, err := a.client.GetProvisionedDevices(ctx, ao.ProvisionedQuery{
        CustomerID: query.Q,
        Page:       query.Page,
        Size:       query.Size,
    })
    if err != nil {
        return nil, err
    }

    items := make([]search.SearchItem, 0, len(res.Results))
    for _, r := range res.Results {
        customerName := r.CustomerID
        if r.CustomerName != nil {
            customerName = *r.CustomerName
        }
        cpes := make([]search.SearchCPE, 0, len(r.Devices))
        for _, d := range r.Devices {
            cpes = append(cpes, aoProvisionedDeviceToSearchCPE(d))
        }
        items = append(items, search.SearchItem{ID: r.CustomerID, Type: "customer", Label: customerName, CPEs: cpes})
    }

    return &search.SearchResult{Customers: items}, nil
}
```

---

## Bước 4: Chọn provider trong handler

Handler lấy capability domain từ tenant router để chọn adapter. Không viết `switch` theo tenant ID hoặc tên provider trong handler.

File: `internal/handlers/<feature>/handler.go`.

```go
tenantID := utils.TenantFromCtx(ctx)
if tenantID == "" {
    return nil, status.Error(codes.InvalidArgument, "x-tenant-id header is required")
}

provider, err := tenant.ResolveAsFromRouter[search.SearchRepo](h.routers, tenantID)
if err != nil {
    return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
}

result, err := provider.Search(ctx, search.SearchQuery{Q: strings.TrimSpace(req.GetQ())})
if err != nil {
    return nil, status.Errorf(codes.Internal, "search failed: %v", err)
}
```

Tenant nằm trong `modules/core/pkg/resources/tenant.yaml`. Provider ID nằm trong `modules/core/pkg/config/constants.go` và phải khớp danh sách `providers` trong tenant YAML. Field `provider` số ít trong tài liệu cũ được giữ để tương thích; cấu hình mới dùng `providers`.

---

## Bước 5: Chuyển kết quả domain sang protobuf

Handler tạo protobuf response sau khi đã chọn provider và adapter hoàn tất việc gộp dữ liệu.

File: `internal/handlers/<feature>/handler.go`.

```go
func (h *Handler) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
    // Resolve tenant/provider as shown above.
    if result == nil {
        return &pb.SearchResponse{}, nil
    }

    return &pb.SearchResponse{
        Customers: searchItemsToPb(result.Customers),
    }, nil
}
```

Tenant đã xác minh được chuyển qua metadata gRPC `x-tenant-id`. Trong RBAC v2 enforce, backend còn kiểm tra assertion; đoạn lấy metadata dưới đây không tự thực hiện xác thực:

```go
tenantID := utils.TenantFromCtx(ctx)
```

---

## Bước 6: Lắp adapter và handler

Đăng ký adapter trong `cmd/server/main.go` và đăng ký handler gRPC trong `internal/handlers/handlers.go`:

```go
if err := routers.Register(adapterAO.NewAOAdapter(config.ProviderAO, aoClient)); err != nil {
    return nil, fmt.Errorf("register ao router: %w", err)
}
if err := routers.Register(cc.NewCloudCheckAdapter(config.ProviderCC, ccClient)); err != nil {
    return nil, fmt.Errorf("register cc router: %w", err)
}

pb.RegisterSearchServiceServer(sv, search.NewHandler(tracer, r))
```

---

## Bước 7: Cấu hình biến môi trường

Cấu hình thông tin truy cập API ngoài trong môi trường thực hành riêng và chuyển các biến cần thiết vào service qua `docker-compose.yaml`.

**`.env` minh họa** — thay địa chỉ bằng fixture hoặc môi trường được cấp cho bạn:
```env
CC_API_HOST=http://127.0.0.1:18081
CC_CLIENT_ID=course-client
CC_CLIENT_SECRET=...
CC_USER=...
CC_PASSWD=...
```

**`docker-compose.yaml`:** thêm dưới `environment:` của service:
```yaml
environment:
  - CC_API_HOST=${CC_API_HOST}
  - CC_CLIENT_ID=${CC_CLIENT_ID}
  - CC_CLIENT_SECRET=${CC_CLIENT_SECRET}
  - CC_USER=${CC_USER}
  - CC_PASSWD=${CC_PASSWD}
```

> **Lưu ý:** thiếu biến môi trường trong container thường gây lỗi xác thực. Kiểm tra tên biến đã được truyền vào service và code đọc biến; không cần in giá trị secret ra terminal.

---

## Bước 8: Cập nhật OpenAPI

Thêm contract endpoint tại `apiSpecs/src/paths/<module>/<version>/<feature>.yaml`:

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
                  data:
                    type: array
                    items:
                      type: object
                      properties:
                        id:    { type: string }
                        type:  { type: string }
                        label: { type: string }
```

---

## Cấu trúc file

```
modules/core/
├── pkg/
│   └── extapi/
│       ├── cloudcheck/
│       │   └── search.go        ← Bước 1: method API ngoài của CloudCheck
│       └── ao/
│           └── search.go        ← Bước 1: method API ngoài của AO
└── broadband/
    ├── pb/
    │   └── search.proto         ← Contract protobuf, sinh lại code sau khi sửa
    ├── cmd/server/main.go       ← Bước 6: lắp adapter và handler
    └── internal/
        ├── domain/search/
        │   ├── entity.go        ← Bước 2: model domain
        │   └── repository.go    ← Bước 2: repository interface
        ├── adapters/
        │   ├── ao/search.go     ← Bước 3: gộp và chuyển dữ liệu AO
        │   └── cc/search.go     ← Bước 3: gộp và chuyển dữ liệu CloudCheck
        └── handlers/search/
            └── handler.go       ← Bước 4–5: chọn provider, chuyển protobuf
```

---

## Lỗi thường gặp

| Vấn đề | Nguyên nhân | Cách xử lý |
| --- | --- | --- |
| `Bad credentials` khi lấy token | Container thiếu cấu hình truy cập | Truyền các biến cần thiết vào `environment:` của service |
| Field rỗng sau khi decode | Tên field JSON không khớp | Kiểm tra response fixture bằng `json.RawMessage`, rồi sửa struct/tag |
| Sửa `pkg/` nhưng không tự build lại | `air` chỉ theo dõi thư mục module | Kiểm tra và bổ sung `"../pkg"` vào `include_dir` của `.docker/air.toml` nếu cấu hình đang dùng cần nó |
| `cannot unmarshal object into []...` | Response là object bao ngoài, không phải mảng trực tiếp | Tạo wrapper struct có key khớp schema thực tế |
