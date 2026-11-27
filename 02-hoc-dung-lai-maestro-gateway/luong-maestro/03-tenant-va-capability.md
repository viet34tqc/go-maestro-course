# 03 — Handler chọn đúng provider cho tenant bằng cách nào?

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: tenant A dùng AO

Giả sử metadata của request có `x-tenant-id = tenant-A`; YAML cấu hình tenant A chọn provider `ao`. Khi handler cần đọc raw-data, nó hỏi router lấy object đã đăng ký cho `ao`, kiểm tra object có method đọc raw-data rồi dùng object đó.

```text
Handler.rawDataRepository(ctx)
  → RequiredTenantIDFromCtx → tenant-A
  → ResolveAsFromRouter[rawdata.Repository](router, tenant-A)
      → registry.providerName → ao
      → router.providers[ao] → object AO adapter
      → provider.(rawdata.Repository) → interface nếu đủ method
  ← trả repository về handler
Handler gọi repository.GetDeviceRawData(...)
  → method của AO adapter → AO client → HTTP
```

Router chọn object; nó không tự gọi `GetDeviceRawData` thay handler. Các bước tra registry/map diễn ra trong bộ nhớ module.

## 2. Tenant ID từ context được lấy ra thế nào?

Code thật — [TenantFromCtx](/home/viet/apps/maestro-api-gateway/modules/core/pkg/utils/tenant.go:13):

```go
func TenantFromCtx(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get("x-tenant-id")
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}
```

Code thật — [RequiredTenantIDFromCtx](/home/viet/apps/maestro-api-gateway/modules/core/pkg/utils/tenant.go:26):

```go
func RequiredTenantIDFromCtx(ctx context.Context) (string, error) {
	tenantID := TenantFromCtx(ctx)
	if tenantID == "" {
		return "", status.Error(codes.InvalidArgument, "x-tenant-id header is required")
	}

	return tenantID, nil
}
```

`metadata.FromIncomingContext` lấy metadata của lời gọi gRPC; helper đọc phần tử đầu của `x-tenant-id` rồi trim khoảng trắng. Không có giá trị thì `RequiredTenantIDFromCtx` trả `InvalidArgument`.

Helper chỉ đọc và kiểm tra dữ liệu có mặt. Nó không xác minh chữ ký, quyền người dùng hoặc quyền truy cập thiết bị; các trách nhiệm đó ở luồng auth.

## 3. Tên provider và object provider nằm ở hai nơi

| Thông tin | Ví dụ | Được chuẩn bị khi nào? |
| --- | --- | --- |
| Cấu hình tenant | tenant A chọn `ao` | Đọc registry tenant lúc startup. |
| Map implementation | `ao` trỏ tới một AO adapter | `routers.Register` lúc startup. |
| Nhóm method handler cần | `rawdata.Repository` yêu cầu `GetDeviceRawData` | Interface trong code domain. |

Code thật — [Registry.providerName](/home/viet/apps/maestro-api-gateway/modules/core/pkg/tenant/registry.go:102):

```go
func (r *Registry) providerName(tenantID string) (string, error) {
	providerNames, err := r.providerNames(tenantID)
	if err != nil {
		return "", err
	}

	return providerNames[0], nil
}
```

Code thật — [ResolveAsFromRouter](/home/viet/apps/maestro-api-gateway/modules/core/pkg/tenant/router.go:107):

```go
func ResolveAsFromRouter[T any](router *Router, tenantID string) (T, error) {
	var zero T
	if router == nil {
		return zero, errors.New("tenant router is nil")
	}

	providerName, err := router.registry.providerName(tenantID)
	if err != nil {
		return zero, err
	}

	router.mu.RLock()
	provider, ok := router.providers[providerName]
	router.mu.RUnlock()
	if !ok {
		return zero, fmt.Errorf("%w: %q for tenant %q", ErrProviderNotFound, providerName, strings.TrimSpace(tenantID))
	}

	capable, ok := provider.(T)
	if !ok {
		return zero, fmt.Errorf("%w: provider %q", ErrCapabilityNotSupported, providerName)
	}

	return capable, nil
}
```

`providerName` chọn provider đầu trong danh sách cấu hình. Router dùng `RLock` khi đọc map rồi nhả lock trước khi trả object; lock này không được giữ suốt lần gọi HTTP đến AO.

`provider.(T)` là kiểm tra kiểu runtime. Ví dụ object có `ID()` nhưng thiếu `GetDeviceRawData` thì không đáp ứng `rawdata.Repository`, dù tên provider là `ao`.

## 4. Handler nhận interface hay tạo adapter mới?

Code thật — [Handler.rawDataRepository](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/raw_data.go:51):

```go
func (h *Handler) rawDataRepository(ctx context.Context) (domain.Repository, error) {
	tenantID, err := utils.RequiredTenantIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	repository, err := tenant.ResolveAsFromRouter[domain.Repository](h.routers, tenantID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "unsupported tenant or Tech Toolbox raw-data capability")
	}
	return repository, nil
}
```

Code thật — [adapter.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/adapters/ao/adapter.go:1):

```go
package ao

import (
	"gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/extapi/ao"
	"gitlab.com/axon-networks2/maestro-api-gateway/modules/core/techtoolbox/internal/domain/rawdata"
	"gitlab.com/axon-networks2/maestro-api-gateway/modules/core/techtoolbox/internal/domain/session"
)

type adapter struct {
	id     string
	client *ao.Client
}

type AdapterService interface {
	ID() string
	rawdata.Repository
	session.Repository
}

func NewAOAdapter(id string, client *ao.Client) AdapterService {
	return &adapter{id: id, client: client}
}

func (a *adapter) ID() string {
	return a.id
}
```

Handler nhận một interface chứa object adapter đã được startup tạo. `AdapterService` gồm cả raw-data và session repositories; handler raw-data chỉ yêu cầu nhóm method nhỏ nó cần.

Không có câu lệnh tạo AO client mới trong `rawDataRepository`. Khi helper trả thành công, dữ liệu thiết bị vẫn chưa được tải: handler phải gọi method trên repository ở bước tiếp theo.

## 5. Lỗi dừng ở đâu và caller thấy gì?

| Tình huống | Chỗ nhận ra | Kết quả ở handler raw-data |
| --- | --- | --- |
| Tenant header rỗng | `RequiredTenantIDFromCtx` | `InvalidArgument`, không gọi AO. |
| Tenant không có provider phù hợp | Registry/router lookup | Helper gộp thành `InvalidArgument`. |
| Có tên provider nhưng chưa đăng ký object | Map provider | Lỗi resolve, chưa gọi AO. |
| Object không đủ method | Type assertion `provider.(T)` | Lỗi capability, chưa gọi AO. |
| Resolve thành công | Trả interface | Handler mới được gọi tác vụ đọc dữ liệu. |

Tách interface nhỏ giúp test có thể cung cấp stub chỉ làm được đúng tác vụ. Đổi lại, map provider chứa các object nhiều loại nên một phần lỗi thiếu method chỉ được phát hiện lúc resolve. Việc đăng ký thành công chưa bảo đảm mọi endpoint đều được provider hỗ trợ.

Tenant router trả lời “dùng implementation nào?”. Auth trả lời “caller này có được làm việc đó không?”. Không dùng kết quả của câu đầu để suy ra câu sau.

## Tự lần theo — có lời giải

**Câu 1. Provider `ao` chỉ có `ID()` thì lỗi trước hay sau HTTP call?**

Trước HTTP call. Router tìm được object nhưng `provider.(rawdata.Repository)` thất bại. Handler chưa nhận được repository dùng được nên không gọi tác vụ upstream.

**Câu 2. Tenant header chỉ có khoảng trắng bị chặn ở đâu?**

`TenantFromCtx` trim thành chuỗi rỗng; `RequiredTenantIDFromCtx` trả `InvalidArgument`. Bước chọn provider chưa được thực hiện.

**Câu 3. Hai tenant đều dùng `ao` thì có hai AO adapter được tạo ở mỗi request không?**

Không theo wiring startup đang xem. Cả hai tên tenant có thể resolve cùng object provider `ao` đã đăng ký. Các request có context/input riêng nhưng dùng lại dependency đó.

**Câu 4. Tenant hợp lệ có chứng minh caller được phép đọc thiết bị không?**

Không. Helper/router không thực hiện quyết định quyền theo người dùng/operation. Cần theo auth filters và backend guard ở bài 06.
