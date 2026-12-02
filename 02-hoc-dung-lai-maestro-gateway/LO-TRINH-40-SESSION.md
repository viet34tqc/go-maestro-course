# Bản đồ 40 session: requirement → quyết định → triển khai

[Mục lục](README.md) · [Đề bài dự án](DE-BAI-DU-AN.md) · [8 epic và cách chia việc](epics/README.md)

Đọc theo epic để theo dõi bối cảnh, phân tích requirement, phân rã story/task và plan. Bảng này giúp tìm bài triển khai của từng quyết định; người hướng dẫn đã giải thích phương án và cung cấp code, không yêu cầu bạn tự giải trước.

Các session giữ nguyên số thứ tự và source mẫu. Mỗi bài có phần dẫn nhập riêng nối requirement với quyết định, trade-off, plan và nghiệm thu. Tự code/chạy tests là tùy chọn. Nếu ghép project, dùng [source milestone](CACH-GHEP-CAC-MILESTONE.md), không gom các lab độc lập vào cùng package.


## Đọc hiểu hệ thống trước khi triển khai

Bắt đầu ở [lộ trình 5 nhóm kiến thức](hieu-he-thong/README.md). Business/actors và system context đi trước; read flow nối UI với backend; Domain Model chỉ rõ ownership/lifecycle; write flow giải thích side effect/realtime; runtime giúp điều tra và đánh giá failure/scaling. Sau đó dùng các epic dưới đây để học cách implement.

Đọc xong một session, quay lại flow tương ứng và chỉ ra kỹ thuật vừa học bảo vệ điều kiện nghiệp vụ nào. Nếu chưa biết actor, input/output và dữ liệu thuộc ai thì cần đọc lại bài nền trước khi đi sâu syntax.

## E01 — Tra cứu đúng thiết bị

[Đọc requirement, phân rã và plan của epic](epics/01-tra-cuu-thiet-bi.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [001](sessions/001/BAI-HOC.md) | Định phạm vi: xây một lát cắt Maestro Gateway bằng Go |
| [002](sessions/002/BAI-HOC.md) | Go module, domain model và ý nghĩa của field chưa biết |
| [003](sessions/003/BAI-HOC.md) | Provider port và fake để thử nghiệp vụ không cần mạng |
| [004](sessions/004/BAI-HOC.md) | Tenant registry và định tuyến không trộn dữ liệu khách hàng |
| [005](sessions/005/BAI-HOC.md) | HTTP server, health và public contract đầu tiên |
| [006](sessions/006/BAI-HOC.md) | Trusted identity: tách AuthN khỏi AuthZ và tenant routing |

## E02 — Provider và độ tin cậy

[Đọc requirement, phân rã và plan của epic](epics/02-provider-va-do-tin-cay.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [007](sessions/007/BAI-HOC.md) | HTTP client ownership, timeout và giới hạn response body |
| [008](sessions/008/BAI-HOC.md) | AO và CloudCheck adapters: normalize mà không mất presence |
| [009](sessions/009/BAI-HOC.md) | Error contract và retry có giới hạn cho thao tác đọc |
| [010](sessions/010/BAI-HOC.md) | Typed configuration và composition root |
| [011](sessions/011/BAI-HOC.md) | Scoped TTL cache, bounded capacity và defensive copy |
| [012](sessions/012/BAI-HOC.md) | Singleflight: caller context khác shared-work context |
| [013](sessions/013/BAI-HOC.md) | Lifecycle: drain, readiness và shutdown có giới hạn |
| [014](sessions/014/BAI-HOC.md) | Boundary tests và hai Go fixtures để chạy end-to-end |
| [015](sessions/015/BAI-HOC.md) | Maestro transport architecture: Protobuf, gRPC, OpenAPI và Envoy |
| [016](sessions/016/BAI-HOC.md) | Lắp gateway hoàn chỉnh, review kiến trúc và bước tiếp theo |

## E03 — Gateway và nhiều service

[Đọc requirement, phân rã và plan của epic](epics/03-gateway-va-nhieu-service.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [017](sessions/017/BAI-HOC.md) | Protocol Buffers: schema, codegen và presence |
| [018](sessions/018/BAI-HOC.md) | gRPC thật: registration, interceptor và deadline |
| [019](sessions/019/BAI-HOC.md) | OpenAPI, HTTP transcoding và Envoy bootstrap |
| [020](sessions/020/BAI-HOC.md) | Service registration, registry và descriptor closure |
| [021](sessions/021/BAI-HOC.md) | xDS thật: snapshots, ADS và ACK/NACK |
| [022](sessions/022/BAI-HOC.md) | Tenant-aware routes và ranh giới trusted header |
| [023](sessions/023/BAI-HOC.md) | Multi-module composition, discovery và lifecycle |
| [024](sessions/024/BAI-HOC.md) | Lắp transport milestone và kiểm tra tích hợp |

## E04 — Danh tính và phân quyền

[Đọc requirement, phân rã và plan của epic](epics/04-danh-tinh-va-phan-quyen.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [025](sessions/025/BAI-HOC.md) | OAuth2, OpenID Connect và Keycloak: đăng nhập có bằng chứng |
| [026](sessions/026/BAI-HOC.md) | JWT verification và trusted principal: đọc claim chưa phải xác thực |
| [027](sessions/027/BAI-HOC.md) | Server session: cookie an toàn và Redis lưu dữ liệu mã hóa |
| [028](sessions/028/BAI-HOC.md) | Refresh, logout và revocation khi có nhiều replica |
| [029](sessions/029/BAI-HOC.md) | Authorization theo role, tenant và resource qua Envoy ext_authz |

## E05 — Dữ liệu và tích hợp

[Đọc requirement, phân rã và plan của epic](epics/05-du-lieu-va-tich-hop.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [030](sessions/030/BAI-HOC.md) | PostgreSQL, pgx pool và dữ liệu tách theo tenant |
| [031](sessions/031/BAI-HOC.md) | Goose, GORM và transaction: optimistic lock, idempotency, outbox |
| [032](sessions/032/BAI-HOC.md) | Milestone identity và data: nối trust boundary vào gateway đã dựng |

## E06 — Nghiệp vụ và migration

[Đọc requirement, phân rã và plan của epic](epics/06-nghiep-vu-va-migration.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [033](sessions/033/BAI-HOC.md) | Tạo business module từ contract đến registration |
| [034](sessions/034/BAI-HOC.md) | Migrate GET với provider fanout và partial result |

## E07 — Action và realtime

[Đọc requirement, phân rã và plan của epic](epics/07-action-va-realtime.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [035](sessions/035/BAI-HOC.md) | Async action, idempotency, outbox và polling |
| [036](sessions/036/BAI-HOC.md) | WebSocket, broadcast và quyền sở hữu subscription |

## E08 — Vận hành và nghiệm thu

[Đọc requirement, phân rã và plan của epic](epics/08-van-hanh-va-nghiem-thu.md).

| Session | Quyết định/kỹ thuật được hướng dẫn |
| --- | --- |
| [037](sessions/037/BAI-HOC.md) | Observability thật với OpenTelemetry và Prometheus |
| [038](sessions/038/BAI-HOC.md) | Docker Compose theo các giai đoạn có thể kiểm chứng |
| [039](sessions/039/BAI-HOC.md) | Kubernetes, CI và artifact có thể tái tạo |
| [040](sessions/040/BAI-HOC.md) | Acceptance, parity, tải và khôi phục toàn hệ thống |

## Cách nối với bốn mốc tích hợp

E01–E02 dẫn tới [snapshot HTTP](UNG-DUNG-HOAN-CHINH.md); E03 tới [transport/bridge](MILESTONE-TRANSPORT.md); E04–E05 tới [identity/data](sessions/032/MILESTONE-IDENTITY-DATA.md); E06–E08 tới [business/system](MILESTONE-SYSTEM.md).

Đọc [scope/parity](PHAM-VI-VA-PARITY.md) khi cần biết mức tương đương với sản phẩm. Unit test, fake service, SQL integration, xDS stream và HTTP xuyên Envoy có bằng chứng khác nhau. Giữ nguyên ghi nhận pass/skip/chưa chạy của từng mốc; đọc xong 40 bài không tự chứng minh full Maestro đã được triển khai.
