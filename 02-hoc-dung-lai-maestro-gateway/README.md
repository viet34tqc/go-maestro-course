# Học dựng lại Maestro Gateway bằng Go — 40 sessions

Bạn sẽ bắt đầu từ một HTTP gateway nhỏ, rồi thêm gRPC, Envoy/xDS, identity, database, business workflows và các công cụ vận hành. Mỗi phần giải thích vấn đề trước, sau đó mới đưa code và bài tập để bạn tự làm.

Đây là lộ trình học cách dựng hệ thống tương tự Maestro. Các milestone có source để tự ghép và test, nhưng chưa phải bản sao đầy đủ mọi API và hành vi của Maestro hiện tại. [Bảng phạm vi và parity](PHAM-VI-VA-PARITY.md) liệt kê 312 HTTP operations để bạn theo dõi phần cần đối chiếu khi muốn đi tiếp tới mục tiêu đó.

## Bắt đầu từ đâu?

Đọc [chuẩn bị](CHUAN-BI.md), rồi xem [lộ trình 40 sessions](LO-TRINH-40-SESSION.md). Nếu đang học tiếp từ bộ 16 buổi cũ, bắt đầu ở [session 017](sessions/017/BAI-HOC.md).

Mỗi session chỉ có một **BAI-HOC.md**, gồm lý thuyết, code mẫu, **Exercises** và **Solutions**. Lời giải nằm trong mục thu gọn để bạn tự làm trước. Code mẫu, implementation, tests và cấu hình đều nằm trong Markdown. Bạn có thể chỉ đọc trước; không phải cài database hay container để xem bài.

Các lab độc lập giúp bạn hiểu từng cơ chế. Khi ghép ứng dụng, dùng source tổng hợp tại các milestone, theo [hướng dẫn ghép](CACH-GHEP-CAC-MILESTONE.md). Không gom tất cả solution.go từ 40 buổi vào một package.

## Bốn chặng học

| Chặng | Sessions | Kết quả và nguồn code tổng hợp |
|---|---|---|
| HTTP foundation | 001–016 | [Gateway Go với provider fixtures, cache và shutdown](UNG-DUNG-HOAN-CHINH.md) |
| Transport và control plane | 017–024 | [Protobuf/gRPC, Envoy transcoding, registration, ADS/xDS và bridge vào foundation](MILESTONE-TRANSPORT.md) |
| Identity và data | 025–032 | [OIDC, JWT, Redis session, ext_authz, PostgreSQL và chương trình ghép](sessions/032/MILESTONE-IDENTITY-DATA.md) |
| Business và vận hành | 033–040 | [Business module, fanout, async action, realtime, observability và deployment/acceptance](MILESTONE-SYSTEM.md) |

## Danh sách sessions

| Buổi | Nội dung | Tài liệu |
|---|---|---|
| 01 | Định phạm vi: xây một lát cắt Maestro Gateway bằng Go | [Mở session](sessions/001/BAI-HOC.md) |
| 02 | Go module, domain model và ý nghĩa của field chưa biết | [Mở session](sessions/002/BAI-HOC.md) |
| 03 | Provider port và fake để thử nghiệp vụ không cần mạng | [Mở session](sessions/003/BAI-HOC.md) |
| 04 | Tenant registry và định tuyến không trộn dữ liệu khách hàng | [Mở session](sessions/004/BAI-HOC.md) |
| 05 | HTTP server, health và public contract đầu tiên | [Mở session](sessions/005/BAI-HOC.md) |
| 06 | Trusted identity: tách AuthN khỏi AuthZ và tenant routing | [Mở session](sessions/006/BAI-HOC.md) |
| 07 | HTTP client ownership, timeout và giới hạn response body | [Mở session](sessions/007/BAI-HOC.md) |
| 08 | AO và CloudCheck adapters: normalize mà không mất presence | [Mở session](sessions/008/BAI-HOC.md) |
| 09 | Error contract và retry có giới hạn cho thao tác đọc | [Mở session](sessions/009/BAI-HOC.md) |
| 10 | Typed configuration và composition root | [Mở session](sessions/010/BAI-HOC.md) |
| 11 | Scoped TTL cache, bounded capacity và defensive copy | [Mở session](sessions/011/BAI-HOC.md) |
| 12 | Singleflight: caller context khác shared-work context | [Mở session](sessions/012/BAI-HOC.md) |
| 13 | Lifecycle: drain, readiness và shutdown có giới hạn | [Mở session](sessions/013/BAI-HOC.md) |
| 14 | Boundary tests và hai Go fixtures để chạy end-to-end | [Mở session](sessions/014/BAI-HOC.md) |
| 15 | Maestro transport architecture: Protobuf, gRPC, OpenAPI và Envoy | [Mở session](sessions/015/BAI-HOC.md) |
| 16 | Lắp gateway hoàn chỉnh, review kiến trúc và bước tiếp theo | [Mở session](sessions/016/BAI-HOC.md) |
| 17 | Protocol Buffers: schema, codegen và presence | [Mở session](sessions/017/BAI-HOC.md) |
| 18 | gRPC thật: registration, interceptor và deadline | [Mở session](sessions/018/BAI-HOC.md) |
| 19 | OpenAPI, HTTP transcoding và Envoy bootstrap | [Mở session](sessions/019/BAI-HOC.md) |
| 20 | Service registration, registry và descriptor closure | [Mở session](sessions/020/BAI-HOC.md) |
| 21 | xDS thật: snapshots, ADS và ACK/NACK | [Mở session](sessions/021/BAI-HOC.md) |
| 22 | Tenant-aware routes và ranh giới trusted header | [Mở session](sessions/022/BAI-HOC.md) |
| 23 | Multi-module composition, discovery và lifecycle | [Mở session](sessions/023/BAI-HOC.md) |
| 24 | Lắp transport milestone và kiểm tra tích hợp | [Mở session](sessions/024/BAI-HOC.md) |
| 25 | OAuth2, OpenID Connect và Keycloak: đăng nhập có bằng chứng | [Mở session](sessions/025/BAI-HOC.md) |
| 26 | JWT verification và trusted principal: đọc claim chưa phải xác thực | [Mở session](sessions/026/BAI-HOC.md) |
| 27 | Server session: cookie an toàn và Redis lưu dữ liệu mã hóa | [Mở session](sessions/027/BAI-HOC.md) |
| 28 | Refresh, logout và revocation khi có nhiều replica | [Mở session](sessions/028/BAI-HOC.md) |
| 29 | Authorization theo role, tenant và resource qua Envoy ext_authz | [Mở session](sessions/029/BAI-HOC.md) |
| 30 | PostgreSQL, pgx pool và dữ liệu tách theo tenant | [Mở session](sessions/030/BAI-HOC.md) |
| 31 | Goose, GORM và transaction: optimistic lock, idempotency, outbox | [Mở session](sessions/031/BAI-HOC.md) |
| 32 | Milestone identity và data: nối trust boundary vào gateway đã dựng | [Mở session](sessions/032/BAI-HOC.md) |
| 33 | Tạo business module từ contract đến registration | [Mở session](sessions/033/BAI-HOC.md) |
| 34 | Migrate GET với provider fanout và partial result | [Mở session](sessions/034/BAI-HOC.md) |
| 35 | Async action, idempotency, outbox và polling | [Mở session](sessions/035/BAI-HOC.md) |
| 36 | WebSocket, broadcast và quyền sở hữu subscription | [Mở session](sessions/036/BAI-HOC.md) |
| 37 | Observability thật với OpenTelemetry và Prometheus | [Mở session](sessions/037/BAI-HOC.md) |
| 38 | Docker Compose theo các giai đoạn có thể kiểm chứng | [Mở session](sessions/038/BAI-HOC.md) |
| 39 | Kubernetes, CI và artifact có thể tái tạo | [Mở session](sessions/039/BAI-HOC.md) |
| 40 | Acceptance, parity, tải và khôi phục toàn hệ thống | [Mở session](sessions/040/BAI-HOC.md) |

## Theo dõi kết quả

[Ghi nhận foundation](KIEM-TRA.md) giữ kết quả kiểm tra của bộ 16 buổi đầu. [Ghi nhận phần mở rộng](KIEM-TRA-MO-RONG.md) tách rõ code đã compile/chạy test, integration test bị Skip và deployment chưa chạy.

[Bộ đối chiếu HTTP](BO-DOI-CHIEU-HTTP.md) giúp so sánh hai implementation với fixture do bạn kiểm soát. Nó hỗ trợ quá trình parity; một GET mẫu chạy được không có nghĩa toàn bộ API của Maestro đã tương đương.
