# Capstone runnable — tenant-aware device gateway

Đây là application học tập hoàn chỉnh cho read path: HTTP handler → application service → provider interface → hai HTTP adapters → upstream fixtures. Code chạy bằng standard library, không import production Maestro. Hai providers trả wire schemas khác nhau nhưng public response thống nhất.

## Prerequisites và cách chạy

Đọc A02–A04, A15, A21, A24, B14–B18, C04, C13–C18. Mọi command bên dưới chạy từ `~/Desktop/go-maestro-course/capstone`.

```bash
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

Tests tự tạo HTTP upstream fixtures bằng `httptest.NewServer`; không cần chạy Maestro, provider account, PostgreSQL hay Redis. Máy/sandbox phải cho phép bind loopback socket.

Có thể kiểm tra actual binary, fixtures và SIGTERM cleanup bằng `python3 smoke_test.py`. Script build vào temporary directory, chọn ports còn trống và chỉ dừng các processes do nó tạo. `-buildvcs=false` trong smoke build giúp standalone example không phụ thuộc VCS metadata của folder cha.

Muốn chạy server để tự gọi, mở terminal 1:

```bash
python3 fixtures.py
```

Terminal 2:

```bash
AO_URL=http://127.0.0.1:18081 CC_URL=http://127.0.0.1:18082 \
GOWORK=off GOTOOLCHAIN=local go run ./cmd/server
```

Terminal 3:

```bash
curl -i -H 'Authorization: Bearer demo-a' http://127.0.0.1:8080/devices/x
curl -i -H 'Authorization: Bearer demo-b' http://127.0.0.1:8080/devices/x
curl -i -H 'X-Tenant-ID: tenant-a' http://127.0.0.1:8080/devices/x
```

Hai calls đầu trả cùng ID nhưng hai tên khác nhau và trạng thái `false`/`null`. Call cuối trả 401: tenant header không phải authentication. `demo-a`/`demo-b` là **development identity fixtures công khai**, chỉ phục vụ thử local; server bind `127.0.0.1`. Để triển khai thật, thay `IdentityResolver` bằng verified identity từ auth boundary, học D07–D09; không dùng các chuỗi mẫu này như credentials.

Nếu ports đã được dùng, chọn ports khác bằng `python3 fixtures.py --ao-port 28081 --cc-port 28082` và đặt `CAPSTONE_PORT=28080`, `AO_URL`/`CC_URL` tương ứng khi chạy server. Không dừng process khác để lấy port cho bài học.

## Đọc code theo thứ tự

1. [service.go](service.go): `Provider`, `Tenant`, scope key, cache, flights và lifecycle ownership.
2. [provider.go](provider.go): URL path escaping, timeout propagation, bounded body, semantic retry và hai wire projections.
3. [http.go](http.go): trusted identity injection, contract mapping và probes.
4. [main.go](cmd/server/main.go): composition root, transport ownership, signal và shutdown.
5. [service tests](service_test.go) và [HTTP tests](http_test.go): đọc scenario trước assertions; giải thích bug nào sẽ làm mỗi test fail.

```mermaid
flowchart LR
    H[HTTP handler + verified identity boundary] --> S[Application service]
    S --> K[Tenant / provider-account / device key]
    K --> C[Bounded TTL cache]
    K --> F[Shared in-flight work]
    F --> P[Provider interface]
    P --> A[AO HTTP adapter]
    P --> B[CloudCheck HTTP adapter]
```

## Những quyết định cần hiểu

**State ownership:** service sở hữu cache/flights và background work. Callers nhận defensive copy, kể cả field `*bool`. Nếu trả trực tiếp pointer trong cached value, caller có thể sửa dữ liệu cho request sau. Config và tenant map được copy lúc tạo; providers và clock dependency phải an toàn khi gọi đồng thời. Constructor kiểm tra nil interface; caller có trách nhiệm không đưa typed-nil implementation vào interface.

**Cancellation:** shared fetch dùng service context + work timeout riêng; caller context chỉ điều khiển việc chờ. Done channel đóng để broadcast completion. `close(done)` xảy ra sau khi ghi result, tạo synchronization; mỗi waiter nhận bản clone. Không truyền request-scoped auth token vào service context. Adapter credentials thuộc cấu hình provider/account ở composition root. Prototype không hỗ trợ rotation runtime; muốn reload phải có policy mới và tests.

**Retry:** chỉ read-only fetch, tối đa hai attempts; HTTP 429/503 được retry với context-aware backoff. Network errors và statuses khác không retry trong policy mẫu. Đây là lựa chọn nhỏ có chủ ý, chưa có jitter, Retry-After hay shared retry quota. Public handler chỉ trả generic message, không lộ response upstream. Body thành công tối đa 64 KiB; malformed/missing fields, invalid state và sai device ID không được cache.

**Cache:** key gồm tenant + provider/account ID + device ID. Cache có TTL và capacity; expire trước, rồi arbitrary eviction khi đầy. Đây không phải LRU, không phải distributed cache. Cache là process-local: hai replicas vẫn có thể fetch cùng resource. C14–C15 giải thích cách thay đổi khi cần scope khác. Thời gian TTL dùng injectable clock; đừng cộng calendar days bằng `24*time.Hour` cho business date logic.

**Shutdown:** `BeginDrain` làm readiness fail và từ chối work mới; HTTP server drain với deadline, sau đó `Close` cancel/join shared work và transport đóng idle connections. Liveness vẫn trả 204. Provider phải tôn trọng context; Go không kill goroutine bị treo. Có thể kiểm thử chính sách này mà không cần Kubernetes, rồi validate drain/routing trên deployment thật ở D12.

## Verification boundary

HTTP sockets và encoding/decoding trong tests là thật; providers dùng dữ liệu fixtures. Chưa có production OIDC, durable store, cluster-wide coalescing, global in-flight limit, ingress TLS, metrics exporter hoặc actual Envoy routing. Cache capacity giới hạn số entries, không giới hạn số unique in-flight requests; đó là bài extension cần process-wide admission control. Application này giúp học cách ghép mechanisms; độ sẵn sàng production cần requirements và integrations riêng.

Làm [bài tập](EXERCISES.md) trước khi mở [đáp án](ANSWERS.md). [Đề bài capstone ban đầu](../CAPSTONE.md) ghi acceptance matrix và design alternatives.
