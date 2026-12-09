# 02 — System Context: ranh giới nào nằm ở đâu?

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn vẽ được browser, gateway, core service, identity, storage và provider. Bạn phân biệt lời gọi method cùng process với network call; chỉ ra control path khác request path và biết chỗ nào không có DB/queue trong flow đang đọc.

## 2. Fundamental concepts

### Một tên sản phẩm có nhiều process

Frontend hiển thị trạng thái và gửi yêu cầu. Envoy là entry point xử lý traffic. Core service như `rpc-techtoolbox` nhận RPC và gọi provider qua adapter/client. `rpc-control` cấp cấu hình xDS và có PDP để quyết định quyền. `rpc-user` xử lý identity/session; user service nay trực tiếp phục vụ ext_authz cho Envoy; Keycloak là OIDC Identity Provider.

Đừng đồng nhất “backend” với một HTTP handler. Cũng đừng coi mọi folder Go là một service: handler, router, adapter và client có thể chỉ là các object trong cùng process.

| Boundary | Trách nhiệm | Không được giao nhầm |
|---|---|---|
| Frontend | User interaction, loading/error/render, query cache và local state | Tự cấp tenant/quyền chỉ từ dữ liệu browser |
| Envoy và auth filters | Match route, áp auth/policy, transcode hoặc proxy | Tự hiểu mọi business rule của provider |
| Core Tech Toolbox | Validate input, resolve tenant capability, gọi domain/provider boundary, map errors | Sở hữu mọi dữ liệu thiết bị vì nó trả được API |
| AO adapter/client | Đổi model/tham số và giao tiếp AO | Render UI hoặc thay chính sách AuthZ của gateway |
| User/Keycloak | Maestro login session và OIDC identity | AO data session cùng tên “session” |
| PostgreSQL/Redis | Giữ dữ liệu theo chức năng đã thiết kế | Bắt buộc nằm trên mọi request đọc thiết bị |

### Storage và async phải nhìn theo flow

Raw-data handler đang đọc không query PostgreSQL và không có gateway TTL cache trong chính nhánh handler→adapter→AO client này. Frontend có React Query cache. Widget configuration là nhánh khác có PostgreSQL và cache riêng. Redis còn phục vụ login session/revocation tùy mode nên vẫn có thể được các tầng auth truy cập trước khi vào business handler.

AO data-session registration dùng POST rồi GET subscription-state. Việc có polling không chứng minh Maestro có message broker/worker queue cho luồng ấy. Nếu chưa tìm thấy producer, broker và consumer, ghi “chưa có bằng chứng trong flow”, đừng vẽ thêm Kafka hoặc một queue chỉ vì tác vụ có độ trễ.

## 3. Mental model

Hãy vẽ hai bản đồ: **ai sở hữu trách nhiệm** và **một request cụ thể đi qua đâu**. Bản đồ toàn hệ thống có thể chứa PostgreSQL nhưng request raw-data không nhất thiết đi qua DB đó. Mũi tên giữa các object không luôn là một network hop.

## 4. Worked examples

```mermaid
flowchart LR
    UI[Browser UI] -->|HTTP| E[Envoy]
    E -->|Credential check| A[Auth boundary]
    E -->|Policy check| C[Control PDP]
    E -->|Transcoded gRPC| T[Tech Toolbox core]
    T -->|HTTP qua AO client| AO[AO provider]
    X[Control xDS] -.->|Cấp config| E
    UI -->|SockJS/STOMP qua gateway| W[Notification proxy]
    W --> AO
```

Sơ đồ đã lược chi tiết auth để nhìn đường dữ liệu; xem [kiến trúc đầy đủ](../KIEN-TRUC-HE-THONG-MAESTRO.md) cho user/ext_authz/Keycloak, storage và mode cấu hình. Request chỉ đi tiếp sau khi các check liên quan cho phép.

Một dependency được lắp vào core:

Code trích từ [main.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go:94). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```go
	aoClient, err := ao.NewAOClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create new ao client: %w", err)
	}
	if err := routers.Register(adapterAO.NewAOAdapter(pkgconfig.ProviderAO, aoClient)); err != nil {
		return nil, fmt.Errorf("register ao router: %w", err)
	}

	return routers, nil
```

`routers.Register` gắn một adapter object vào router trong memory. Nó khác service registration gửi descriptor/address lên Control. Router chọn implementation theo tenant; Control giúp Envoy tìm process backend.

## 5. Why & Trade-offs

Tách các boundary giúp thay provider và test business logic, đổi lại thêm mapping/config và nhiều nơi có thể sai. Không phải request nào cũng cần đi qua nhiều service. Điều cần học là vì sao boundary tồn tại và bằng chứng nó thật sự tham gia use case, thay vì cố tăng số component trong sơ đồ.

## 6. Bài tập đọc hệ thống

1. Cache của React Query và Redis session có thay thế nhau được không?
2. AO adapter và AO là một process hay hai vai trò khác nhau?
3. Đăng ký router thành công có chứng minh Envoy đã nhận route không?

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Không. React Query giữ kết quả đọc phía client; Redis session giữ trạng thái identity phía server. Scope, lifetime và authority khác nhau.
2. Adapter là object Go của core; AO là external provider. Gọi adapter method chưa phải network, client gửi HTTP mới đi qua mạng.
3. Không. Cần tách tenant router registration, service registration và Envoy nhận/chấp nhận xDS config. Mỗi bước có evidence riêng.

</details>

## Đọc tiếp và nguồn đối chiếu

[Bài 03 — Read flow](03-read-flow.md) · [10 flow backend](../LUONG-BEN-TRONG-MAESTRO.md) · [Session 015](../sessions/015/BAI-HOC.md).

Nguồn: [raw_data.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/raw_data.go); [snapshot.go](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go); [TechToolboxRawData.query.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxRawData/TechToolboxRawData.query.ts).
