# Integrations dùng để làm gì?

Labs giúp học cơ chế nhỏ. Integrations cho bạn thử libraries thật và, ở phần database, PostgreSQL thật. Chưa cần chạy khi mới đọc Go.

| Phần | Cần gì? |
|---|---|
| [database](database/README.md) | PostgreSQL riêng, có Docker Compose đi kèm; Go 1.25.7+ |
| [maestro-stack](maestro-stack/README.md) | Public Go dependencies; tests tự mở local servers, Redis dùng miniredis |

Không cần cài Redis server. Miniredis là emulator, chưa kiểm tra Redis cluster/failover thật. Dependencies Go có thể cần tải qua network một lần.

```sh
make integrations
```

Chạy từ course root. Thiếu COURSE_DATABASE_DSN thì DB test skip, chưa có nghĩa đã chạy DB thật. DSN có nhưng lỗi thì test fail. [Verification](../VERIFICATION.md) ghi kết quả đã kiểm tra.
