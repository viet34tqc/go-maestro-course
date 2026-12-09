# Dùng chung adapter và chọn provider theo tenant

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

[Mục lục bản dịch](README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md)

Nguồn: [domain_singleton_tenant_specific.md](/home/viet/apps/maestro-api-gateway/docs/domain_singleton_tenant_specific.md). Dịch và biên tập ngày **25/11/2026**, theo checkout `420b7654`. Tên API, identifier và code minh họa được giữ để đối chiếu source; các đoạn code rời cần ghép đúng package và dependencies khi thực hành.

Bài này mô tả khả năng của router. Không phải endpoint BFF nào cũng gọi nhiều provider: cần lần theo caller để biết endpoint cụ thể dùng helper nào.

Tài liệu giải thích cách gateway chọn implementation của domain theo từng tenant, đặc biệt trong `core/broadband`.

Có thể hình dung như sau:

```text
Một contract domain chung + adapter tạo lúc startup + chọn adapter theo tenant lúc xử lý request
```

Handler gọi interface của domain. Handler không trực tiếp chọn client cụ thể của provider. Tenant router dùng `x-tenant-id` để tìm danh sách provider đã cấu hình cho tenant, rồi trả adapter có hỗ trợ capability được yêu cầu. Capability là một nhóm chức năng nhỏ được biểu diễn bằng interface.

Phần lớn handler lấy provider đầu tiên trong cấu hình tenant. Luồng kiểu BFF có thể lấy tất cả provider hỗ trợ capability, gọi chúng qua worker pool dùng chung của router và gộp kết quả thành công theo logic của bên gọi.

## Vì sao cần cách tổ chức này?

Gateway phục vụ nhiều tenant; mỗi tenant có thể dùng hệ thống cung cấp dữ liệu khác nhau.

Ví dụ:

```yaml
tenants:
  - name: BSPD
    id: bspd
    providers:
      - ao

  - name: DT
    id: dt
    providers:
      - cc
      - ao
```

Hai tenant có thể gọi cùng endpoint công khai nhưng gateway chọn các adapter khác nhau:

```text
bspd -> ao adapter -> AO API          (đường gọi một provider mặc định)
dt   -> cc adapter -> CloudCheck API  (đường gọi một provider mặc định)
dt   -> cc + ao adapters              (đường BFF gọi nhiều provider)
```

API công khai và logic handler vẫn ổn định vì các adapter cùng cung cấp một interface capability của domain.

## “Domain singleton” ở đây nghĩa là gì?

Đây không phải cách tạo một biến toàn cục có thể sửa đổi rồi cho cả chương trình dùng chung.

Trong code này, “singleton” diễn tả việc tạo adapter một lần khi service khởi động, rồi đăng ký chúng vào một router instance.

Luồng khởi động:

```go
routers, err := tenant.NewRouter(registry)

aoClient, err := ao.NewAOClient(ctx)
ccClient, err := cloudcheck.NewCloudCheckClient(ctx)

routers.Register(adapterAO.NewAOAdapter(config.ProviderAO, aoClient))
routers.Register(cc.NewCloudCheckAdapter(config.ProviderCC, ccClient))
```

Router còn sở hữu worker pool cho các helper BFF gọi nhiều provider. Pool chỉ khởi động khi được dùng lần đầu. Có thể cấu hình số worker khi tạo router:

```go
routers, err := tenant.NewRouter(
	registry,
	tenant.WithProviderWorkerCount(8),
)
```

Sau khi khởi động, handler dùng lại router và các adapter đã đăng ký cho những request tiếp theo.

Những đặc điểm cần nhớ:

- Không tạo lại provider client cho mỗi request.
- Adapter được đăng ký một lần khi khởi động.
- Handler nhận router qua dependency injection, tức truyền dependency từ bên ngoài vào.
- Các lời gọi BFF tới nhiều provider dùng chung worker pool do router sở hữu.
- Mỗi request được chọn provider theo tenant ID của chính request đó.

## “Chọn theo tenant” nghĩa là gì?

Danh tính tenant được chuyển tới handler qua metadata `x-tenant-id`.

User service ext_authz cấp header sau bước xác thực ở develop 0e676212. Handler đọc metadata gRPC và đưa tenant ID vào router. Trong RBAC v2 enforce, header này phải nhất quán với assertion đã xác minh; header client tự khai không phải bằng chứng danh tính.

Router thực hiện chuỗi tra cứu:

```text
Tenant ID -> cấu hình tenant -> danh sách provider -> adapter đã đăng ký -> interface domain cần dùng
```

Với đường xử lý một provider thông thường, `ResolveAsFromRouter` dùng provider đầu tiên trong cấu hình tenant:

```go
tenantID := utils.TenantFromCtx(ctx)
provider, err := tenant.ResolveAsFromRouter[search.SearchRepo](h.routers, tenantID)
if err != nil {
	return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
}

result, err := provider.Search(ctx, query)
```

Handler yêu cầu interface `search.SearchRepo`, thay vì yêu cầu trực tiếp AO hoặc CloudCheck.

Với luồng BFF gộp dữ liệu, `ResolveAllAsFromRouter` trả các adapter đã cấu hình có hỗ trợ capability cần dùng:

```go
providers, err := tenant.ResolveAllAsFromRouter[search.SearchRepo](h.routers, tenantID)
```

Thông thường nên dùng các helper gọi provider ở mức cao hơn bên dưới thay vì tự điều phối từng lời gọi.

## Interface của domain

Interface domain mô tả điều gateway cần ở provider, không đưa chi tiết API riêng của provider vào contract.

Ví dụ:

```go
type SearchRepo interface {
	Search(ctx context.Context, query SearchQuery) (*SearchResult, error)
}
```

Package domain sở hữu:

- Kiểu dữ liệu request/query.
- Kiểu dữ liệu kết quả/entity.
- Các repository interface nhỏ theo capability.

Package adapter sở hữu:

- Việc gọi API provider qua client.
- Cách xử lý request/response riêng của provider.
- Việc chuyển response provider sang model domain.

Nhờ vậy, handler không phụ thuộc cách triển khai cụ thể của provider.

## Luồng khi xử lý request

```text
Request từ client
  -> Tầng auth xác minh danh tính
  -> user service ext_authz cấp x-tenant-id
  -> Handler gRPC đọc tenant ID
  -> Handler yêu cầu capability domain từ router
  -> Router tra danh sách provider theo tenant ID
  -> Router tìm các adapter đã đăng ký
  -> Router kiểm tra adapter có triển khai interface cần dùng
  -> Handler gọi method của interface domain
  -> Adapter gọi API provider qua client
  -> Adapter chuyển response provider sang domain
  -> Handler chuyển kết quả domain sang protobuf response
```

Với BFF gọi nhiều provider:

```text
Request từ client
  -> Handler đọc tenant ID
  -> Helper BFF tìm các provider hỗ trợ capability
  -> Helper gửi công việc gọi provider vào worker pool của router
  -> Helper trả map theo provider hoặc dữ liệu được bên gọi gộp
  -> Helper có thể trả kết quả thành công một phần và lỗi từng provider
```

## Trách nhiệm của router

Router trong `modules/core/pkg/tenant/router.go` có ba trách nhiệm chính.

Thứ nhất, giữ các adapter đã đăng ký:

```go
providers map[string]any
```

Thứ hai, tìm một hoặc nhiều provider của tenant và kiểm tra từng adapter có triển khai capability được yêu cầu hay không:

```go
capable, ok := provider.(T)
if !ok {
	return zero, ErrCapabilityNotSupported
}
```

Mỗi provider chỉ cần triển khai chức năng thật sự hỗ trợ. Không cần ép mọi provider đáp ứng một interface khổng lồ bằng các method giả.

Thứ ba, sở hữu worker pool dùng chung cho các lời gọi BFF tới nhiều provider:

```go
routers, err := tenant.NewRouter(registry, tenant.WithProviderWorkerCount(8))
```

Pool được khởi động khi dùng lần đầu và được cả `CallAllAsFromRouter` lẫn `CallPartialAsFromRouter` dùng lại.

## Trách nhiệm của registry

Registry trong `modules/core/pkg/tenant/registry.go` quản lý cấu hình tenant.

Registry đọc YAML, kiểm tra tenant ID và ánh xạ tenant ID sang danh sách provider có thứ tự.

Ví dụ:

```text
tenant "bspd" -> providers ["ao"]
tenant "dt"   -> providers ["cc", "ao"]
```

Provider đầu tiên là mặc định của `ResolveAsFromRouter`.

Field cũ `ProviderName` vẫn được chuẩn hóa để tương thích với code trước đây. Khi viết tenant YAML mới, dùng `providers`.

## Helper BFF gọi nhiều provider

Luồng BFF có thể cần gọi nhiều provider của tenant rồi ghép kết quả. Package tenant có hai helper trong `modules/core/pkg/tenant/bff.go`.

`CallAllAsFromRouter` gọi tất cả provider hỗ trợ capability. Nếu bất kỳ lời gọi nào lỗi, helper trả lỗi.

```go
response, err := tenant.CallAllAsFromRouter[search.SearchRepo, *search.SearchResult](
	ctx,
	h.routers,
	tenantID,
	func(ctx context.Context, provider search.SearchRepo) (*search.SearchResult, error) {
		return provider.Search(ctx, query)
	},
)
```

Mặc định, `response` là map có key là provider ID:

```go
map[string]*search.SearchResult
```

`CallPartialAsFromRouter` cũng gọi tất cả provider hỗ trợ capability nhưng giữ kết quả thành công một phần. Lỗi được trả trong map có key là provider ID.

```go
result, err := tenant.CallPartialAsFromRouter[search.SearchRepo, *search.SearchResult](
	ctx,
	h.routers,
	tenantID,
	func(ctx context.Context, provider search.SearchRepo) (*search.SearchResult, error) {
		return provider.Search(ctx, query)
	},
)

responses := result.Response
providerErrors := result.Errors
```

Mặc định, `result.Response` cũng là map theo provider ID, chỉ chứa response thành công.

Cả hai helper cho phép bên gọi định dạng kết quả bằng `WithDoResponse`. Router không tự định nghĩa cách gộp dữ liệu vì mỗi endpoint có quy tắc riêng.

```go
response, err := tenant.CallAllAsFromRouter[search.SearchRepo, *search.SearchResult](
	ctx,
	h.routers,
	tenantID,
	func(ctx context.Context, provider search.SearchRepo) (*search.SearchResult, error) {
		return provider.Search(ctx, query)
	},
	tenant.WithDoResponse(func(
		responses []*search.SearchResult,
		byProvider map[string]*search.SearchResult,
	) (any, bool) {
		return mergeSearchResults(responses), true
	}),
)
```

Nếu `WithDoResponse` trả `ok=false`, helper dùng lại map theo provider ID.

## Thêm tenant mới

Để thêm tenant dùng provider đã có:

1. Thêm tenant vào YAML cấu hình tenant.
2. Đặt `id` khớp giá trị tenant được xác minh và chuyển qua `x-tenant-id`.
3. Đặt `providers` gồm các provider ID đã đăng ký.
4. Đặt provider mặc định cho đường gọi một provider ở đầu danh sách.
5. Kiểm tra các provider có hỗ trợ capability mà endpoint của tenant cần.

Ví dụ:

```yaml
tenants:
  - name: New Tenant
    id: new-tenant
    providers:
      - ao
      - cc
```

Nếu các provider đã hỗ trợ đủ capability, không cần sửa handler.

## Thêm provider mới

Các bước:

1. Thêm hằng số định danh provider.
2. Bổ sung cấu hình client nếu cần.
3. Tạo package adapter cho provider.
4. Triển khai các interface domain nhỏ mà provider hỗ trợ.
5. Đăng ký adapter khi khởi động.
6. Thêm provider ID vào danh sách `providers` của tenant trong YAML.

Adapter phải cung cấp ID:

```go
func (a *adapter) ID() string {
	return a.id
}
```

ID phải khớp một giá trị trong danh sách `providers` của tenant.

## Cách viết handler phù hợp

Handler lấy capability domain từ router:

```go
provider, err := tenant.ResolveAsFromRouter[cpe.WanConfigRepo](h.routers, tenantID)
if err != nil {
	return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
}

result, err := provider.GetWanConfig(ctx, query)
```

Cách này giúp handler xử lý đúng tenant mà vẫn độc lập với provider cụ thể.

Với handler BFF chủ đích gọi nhiều provider, dùng helper BFF:

```go
result, err := tenant.CallPartialAsFromRouter[cpe.WanConfigRepo, *cpe.WanConfigResult](
	ctx,
	h.routers,
	tenantID,
	func(ctx context.Context, provider cpe.WanConfigRepo) (*cpe.WanConfigResult, error) {
		return provider.GetWanConfig(ctx, query)
	},
)
```

## Cách viết cần tránh

Tránh rẽ nhánh trực tiếp theo tenant ID trong handler:

```go
switch tenantID {
case "bspd":
	return h.ao.GetWanConfig(ctx, query)
case "dt":
	return h.cc.GetWanConfig(ctx, query)
}
```

Cách đó làm logic chọn provider theo tenant bị rải rác và khiến việc thêm tenant khó hơn.

Router tập trung quyết định tenant dùng provider nào vào một nơi.

## Lợi ích

- Handler độc lập với provider cụ thể.
- Có thể đổi provider của tenant chỉ bằng YAML khi capability tương thích.
- Tenant có thể dùng nhiều provider cho BFF mà không cần thêm `switch` vào handler.
- Adapter được dùng lại qua nhiều request.
- BFF dùng worker pool của router thay vì tạo goroutine không giới hạn.
- Provider triển khai các interface nhỏ thay vì một interface quá lớn.
- Logic chuyển đổi dữ liệu riêng của provider nằm trong adapter.
- Tenant hoặc capability không được hỗ trợ được báo lỗi nhất quán.

## Các file chính

| Khu vực | Đường dẫn trong repository Maestro |
| --- | --- |
| Router theo tenant | `modules/core/pkg/tenant/router.go` |
| Helper BFF gọi nhiều provider | `modules/core/pkg/tenant/bff.go` |
| Registry cấu hình tenant | `modules/core/pkg/tenant/registry.go` |
| Lắp dependency Broadband khi khởi động | `modules/core/broadband/cmd/server/main.go` |
| YAML cấu hình tenant | `modules/core/pkg/resources/tenant.yaml` |
| Interface domain Broadband | `modules/core/broadband/internal/domain/*/repository.go` |
| Adapter provider Broadband | `modules/core/broadband/internal/adapters` |
| Bài lần theo code tenant | [03 — Tenant và capability](../luong-maestro/03-tenant-va-capability.md) |

## Ghi nhớ

Mô hình dùng chung adapter và chọn theo tenant có thể diễn tả như sau:

```text
Gateway có contract domain chung và các adapter được đăng ký lúc khởi động.
Mỗi request dùng tenant ID để chọn adapter đáp ứng contract domain đó.
```

Domain quy định hệ thống cần gì. Adapter quy định mỗi provider đáp ứng bằng cách nào. Cấu hình tenant quyết định dùng provider nào. Handler thông thường dùng provider đầu tiên; BFF có thể gọi nhiều provider qua worker pool của router rồi gộp theo quy tắc riêng của endpoint.
