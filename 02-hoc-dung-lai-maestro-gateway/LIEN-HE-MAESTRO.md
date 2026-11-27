# Bản học liên hệ với Maestro Gateway thế nào?

[Mục lục](README.md) · [Ứng dụng hoàn chỉnh](UNG-DUNG-HOAN-CHINH.md)

Mục tiêu của phần này là học dựng backend bằng Go qua các quyết định thiết kế xuất hiện trong Maestro Gateway. Bạn tự xây một luồng đọc device có nhiều providers rồi dùng luồng ấy để hiểu các boundary lớn hơn. Code bài học chạy độc lập; không import private packages hoặc cần cấu hình production.

## Chặng học hiện tại

Bộ học đã mở rộng thành 40 sessions. Phần đối chiếu nền tảng bên dưới mô tả snapshot HTTP 001–016. Từ 017–024 có implementation Protobuf/gRPC, Envoy/xDS và provider bridge; 025–032 ghép identity/data; 033–040 bổ sung business và vận hành. Xem [cách ghép các milestone](CACH-GHEP-CAC-MILESTONE.md) và [phạm vi/parity](PHAM-VI-VA-PARITY.md) để biết phần nào đã có source và phần nào còn phải triển khai, chạy test hoặc đối chiếu.

## Hai lớp cần phân biệt

Trong architecture Maestro, Go core modules xử lý nghiệp vụ, BFF và provider integration. Envoy xử lý traffic ở data plane; Go control plane tạo và phân phối cấu hình xDS. Vì vậy, viết một HTTP handler bằng Go là cách học request path và business boundary, chưa đồng nghĩa đã dựng lại proxy layer.

Bản học làm phần request path trước để bạn nhìn thấy dữ liệu, context và error đi qua các lớp. Sau đó buổi 15 chỉ ra nơi cần thêm protobuf/gRPC, OpenAPI và control/data plane. Cách tách này giúp bạn hiểu được lý do có mỗi thành phần trước khi phải chạy cả một stack.

## Đối chiếu các phần

| Phần trong bản học | Ý tưởng áp dụng vào Maestro | Điểm mở rộng |
|---|---|---|
| Device, Provider và Service | Domain model, consumer-defined port và orchestration | Tách capabilities theo endpoint thay vì một interface rất lớn |
| AO/CloudCheck HTTPProvider | External API client và adapter normalization | Thêm endpoints, authentication và policy riêng của mỗi provider |
| Tenant → Provider mapping | Tenant-aware routing | Registry và config có validation, version và update lifecycle |
| IdentityResolver | Trusted identity boundary trước xử lý nghiệp vụ | OIDC/JWT verification, sessions và resource authorization |
| HTTP Handler | Transport boundary của một core/BFF endpoint | gRPC service cùng HTTP/JSON transcoding theo contract |
| Cache và shared fetch | Tránh lặp upstream calls trong một phạm vi dữ liệu | TTL/LRU, invalidation, Redis, distributed coordination khi có requirements |
| BeginDrain, Close và health | Resource ownership và graceful lifecycle | Phối hợp gRPC server, Envoy, probes và termination deadlines |

## Đọc source thật khi muốn đối chiếu

Các đường dẫn sau là gợi ý đọc source, không phải dependencies để chạy bài học:

- `modules/core/broadband/internal/adapters/cc/adapter.go`: constructor, unexported struct, ID() và interface composition của CloudCheck adapter.
- `modules/core/broadband/internal/bff`: cách tách controllers và models cho responses phục vụ frontend.
- `modules/core/pkg/extapi/cloudcheck`: HTTP client và các thao tác riêng của provider.
- `modules/core/broadband/cmd/server/main.go`: composition root và wiring một core service.
- `modules/infra/control/internal/registration`: nhận service registrations và yêu cầu publish cấu hình.
- `modules/infra/control/internal/xds`: tạo và phục vụ cấu hình cho Envoy.
- `modules/infra/user/cmd/server/main.go`: wiring identity/session dependencies và server lifecycle.

Tên folders chỉ giúp tìm điểm bắt đầu. Khi đánh giá một behavior cụ thể, hãy lần theo caller, implementation và tests của behavior ấy; không suy ra mọi bảo đảm từ tên package.

## Sau bản chạy đầu tiên

Chỉ thêm một thành phần khi bạn nêu được requirement cần nó và cách kiểm tra nó. Ví dụ, khi cần public HTTP contract và internal gRPC, triển khai protobuf service, generated client/server rồi kiểm thử cả đường gRPC và transcoding. Khi cần session dùng chung qua replicas, thiết kế Redis scope, expiration và refresh coordination. Khi cần cập nhật routes độc lập với backend releases, đi tiếp tới service registration, descriptors và xDS snapshots.

Các bước ấy có chi phí vận hành và failure modes riêng. Học cách nêu điều kiện luôn đúng, viết test ở boundary và quan sát request thật giúp bạn tiến từ bản học này tới hệ thống lớn hơn mà vẫn biết phần nào đã được chứng minh.


## Theo từng flow qua code sản phẩm

[Bản đồ luồng bên trong Maestro](LUONG-BEN-TRONG-MAESTRO.md) dẫn tới 10 walkthrough có code source inline. Phần này theo các implementation cụ thể trong checkout; đối chiếu với [phạm vi/parity của bộ học](PHAM-VI-VA-PARITY.md) để phân biệt flow sản phẩm với code minh họa trong sessions.
