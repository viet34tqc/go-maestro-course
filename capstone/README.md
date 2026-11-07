# Capstone — ghép các bài thành một application

Application nhận GET /devices/{id}, chọn provider theo tenant, lấy dữ liệu rồi trả một response chung. Hai local HTTP servers đóng vai AO và CloudCheck.

## Đọc theo một request

```text
HTTP handler → Service.Get → cache hoặc shared fetch → HTTP provider → response
```

| File | Điều cần chú ý |
|---|---|
| [service.go](service.go) | Key gồm tenant/provider/device; cùng key chờ chung fetch |
| [provider.go](provider.go) | Gọi HTTP, giới hạn body, đổi hai kiểu dữ liệu và phân loại lỗi |
| [http.go](http.go) | Lấy tenant từ identity resolver và trả HTTP response |
| [main.go](cmd/server/main.go) | Tạo dependencies, chạy server và shutdown |
| [service tests](service_test.go), [HTTP tests](http_test.go) | Các tình huống cần xử lý đúng |

## Ví dụ để tự theo dõi

**A và B cùng đọc device x:** cache key phải khác nhau theo tenant. Nếu key chỉ là x, B có thể nhận dữ liệu của A.

**Hai callers cùng key:** A bắt đầu fetch, B đến khi fetch còn chạy. A cancel thì A dừng chờ; B vẫn nhận kết quả. Fetch dùng timeout riêng của service.

**Sửa dữ liệu nhận được:** Device có Online *bool. Copy struct vẫn dùng chung địa chỉ bool; service phải copy cả bool để caller không sửa cache.

**Provider lỗi:** read-only fetch retry HTTP 429/503 tối đa hai attempts theo policy mẫu. Body thành công tối đa 64 KiB; malformed data/sai ID không được cache. Đừng dùng nguyên retry policy này cho writes.

**Shutdown:** BeginDrain chặn work mới và làm readiness fail. Server đợi requests với timeout; Close cancel/join shared work. Provider phải tôn trọng context thì work mới dừng được.

## Chạy tests

Không cần database, Redis hoặc provider account. Tests cần được mở local HTTP sockets.

```bash
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

`python3 smoke_test.py` build binary, chọn ports động, tạo providers, kiểm tra hai tenants rồi SIGTERM và cleanup.

## Tự gọi API

Chạy mỗi block ở terminal riêng, từ thư mục capstone:

```bash
python3 fixtures.py
```

```bash
AO_URL=http://127.0.0.1:18081 CC_URL=http://127.0.0.1:18082 \
GOWORK=off GOTOOLCHAIN=local go run ./cmd/server
```

```bash
curl -i -H 'Authorization: Bearer demo-a' http://127.0.0.1:8080/devices/x
curl -i -H 'Authorization: Bearer demo-b' http://127.0.0.1:8080/devices/x
curl -i -H 'X-Tenant-ID: tenant-a' http://127.0.0.1:8080/devices/x
```

Hai calls có bearer fixture trả dữ liệu khác nhau. Call chỉ có X-Tenant-ID trả 401. demo-a/demo-b là dữ liệu mẫu công khai, không phải production credentials; server bind loopback. Production cần verified identity từ auth integration thật.

Ports đã được dùng thì đổi bằng `fixtures.py --ao-port ... --cc-port ...`, CAPSTONE_PORT và AO_URL/CC_URL tương ứng. Không dừng process khác để lấy port.

## Cần bổ sung gì nếu dùng thật?

Cache có TTL/capacity nhưng bỏ entry tùy ý khi đầy, không phải LRU. Cache/coalescing chỉ trong một process. Chưa có tổng in-flight limit, OIDC thật, durable store hoặc Envoy. [Bài tập](EXERCISES.md) và [đáp án](ANSWERS.md) giúp thêm từng phần. [Verification](../VERIFICATION.md) ghi phần đã chạy thật.
