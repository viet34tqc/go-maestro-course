# Kiểm tra bản viết lại — 2026-11-07

Bản này sửa cách diễn đạt của **82 bài và 82 đáp án**, thêm ví dụ ngay trong phần Lý thuyết và rút gọn các hướng dẫn. Technical terms giữ tiếng Anh và được giải thích bằng tình huống cụ thể.

## Đã kiểm tra gì?

| Phần | Kết quả |
|---|---|
| Ví dụ Go đầy đủ trong Lý thuyết | 82/82 chương trình chạy được và khớp chính xác comment Output |
| Files, headings, links và code fences | Pass cho đủ 82 bài và đáp án |
| Python tests của bộ kiểm tra | 9/9 pass |
| Code Go trong labs/integrations/capstone | Giữ nguyên, đã so SHA256 với bản trước khi sửa |
| Student exercises và tests | Giữ nguyên |

Dùng **Go 1.26.5 linux/amd64**, Python 3.12.3. [Log chạy ví dụ](verification/plain-theory.log), [log tài liệu](verification/plain-docs.log), [kiểm tra giữ nguyên code](verification/plain-writing.json).

Review đã bổ sung lại những ý dễ mất khi rút gọn: SharedFetch chưa tự gom nhiều callers; SQL JOIN phải ghép tenant và ID; idempotency lookup phải chạy trước version check để retry cũ vẫn nhận đúng kết quả.

## Tự kiểm tra lại

Từ course root:

```sh
make docs
make theory-examples
```

Lệnh đầu kiểm tra tài liệu. Lệnh sau chạy các Go programs đầy đủ trong Lý thuyết và so output. Những đoạn trích cần ghép thêm code hoặc ví dụ cố ý sai được ghi rõ, không bị xem như chương trình chạy riêng.

Chỉ đọc Markdown thì không cần cài môi trường. Muốn chạy examples thì cần Go; một số HTTP examples/tests cần mở local socket.

## Các kết quả trước đó

Lần sửa này không đổi code chạy của application. Không chạy lại PostgreSQL, Docker, Envoy, Keycloak hoặc Kubernetes chỉ để sửa câu chữ. [Báo cáo trước khi viết lại](VERIFICATION-BEFORE-PLAIN.md) giữ kết quả tests/race/integrations đã chạy trước đó và các giới hạn của chúng.
