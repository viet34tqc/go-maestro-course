# Library và infrastructure integrations

Các modules ở đây tách khỏi bốn offline lesson modules. Chúng sử dụng public libraries thật, có `go.mod/go.sum` riêng. Lần tải dependencies đầu cần module cache/network. `make check` kiểm tra offline references và capstone; `make integrations` chạy suites ở đây.

Offline lessons có floor Go 1.25.0; database module cần Go 1.25.7+ theo phiên bản Goose đã pin. Phiên bản toolchain thực sự chạy toàn bộ bản này ghi trong verification report.

| Module | Chủ đề | Điều cần phân biệt |
|---|---|---|
| [Database](database/README.md) | PostgreSQL, pgx/database/sql, GORM và Goose migrations | DryRun/mock không phải actual SQL execution; DSN thiếu phải báo skip rõ ràng. |
| [Maestro stack](maestro-stack/README.md) | Protobuf/protojson, gRPC, WebSocket, Redis client và instrumentation | In-process protocol/library tests không chứng minh Envoy, Keycloak hoặc Kubernetes deployment thật. |

```bash
cd ~/Desktop/go-maestro-course
make integrations
```

HTTP/WebSocket tests cần được mở loopback sockets. PostgreSQL tests cần một database riêng cho học tập; chỉ dùng DSN local/test, đọc README module trước khi chạy migration. Không dùng production credentials hoặc database chung của Maestro để luyện tập.

Nếu thiếu prerequisites, ghi rõ command bị chặn hoặc test bị skip. Không đổi test thành mock chỉ để gọi đó là integration pass. Xem [verification report](../VERIFICATION.md) để biết evidence của bản học liệu này.
