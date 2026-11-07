# Cách đọc và thực hành

## Chỉ đọc cũng được

Đọc ví dụ, thử đoán kết quả rồi xem giải thích. Tự trả lời câu hỏi trước khi mở đáp án. Khi chưa có thời gian thực hành, bạn chưa cần cài môi trường.

## Một bài gồm những files nào?

```text
01-go-idioms/
  lessons/a05.md        Bài học và đề bài
  answers/a05.md        Đáp án
  labs/a05/             Code mẫu hoàn chỉnh
  exercises/a05/        Nơi bạn tự implement
```

Labs cũng chứa lời giải. Nếu muốn tự làm trước, chưa nên mở toàn bộ source ở đó.

## Chạy code mẫu

Cần Go 1.25.0+ cho bốn lesson modules. [Verification](VERIFICATION.md) ghi phiên bản đã dùng để kiểm tra. Python và Make cần cho commands tổng hợp.

```sh
cd ~/Desktop/go-maestro-course/01-go-idioms
GOWORK=off go test -v ./labs/a05
```

Một số labs là thư viện, chạy qua tests/Examples và không có main. Bài có main sẽ ghi lệnh go run. GOWORK=off giúp dùng đúng module học tập thay vì workspace đang mở trong IDE.

## Làm bài tập

Viết phần còn thiếu trong starter rồi chạy:

```sh
GOWORK=off go test -tags exercise ./exercises/a05
```

Chưa implement thì test fail với exercise not implemented. Làm xong thì cùng test đó phải pass. Giữ nguyên yêu cầu và tests; nếu compile lỗi, sửa lỗi đó trước.

## Commands ở course root

| Lệnh | Làm gì? |
|---|---|
| make docs | Kiểm tra links, headings và files của 82 bài |
| make check | Kiểm tra tài liệu, format, vet, code mẫu và lời giải |
| make theory-examples | Chạy Go examples đầy đủ trong phần Lý thuyết và so output |
| make examples | Chạy ví dụ chính của từng lab |
| make race | Chạy reference tests với race detector |
| make solutions | Thử lời giải trên tests của bài tập trong bản sao tạm |
| make capstone | Tests của application tổng hợp |
| make integrations | Tests với libraries thật; DB test cần DSN |

Make solutions không sửa bài làm: nó copy module sang thư mục tạm, thay starter bằng reference và giữ nguyên tests. Assets của go:embed cũng được copy theo.

Make exercise-contracts dành cho người biên soạn để kiểm tra starters nguyên bản còn fail như dự kiến. Sau khi đã giải bài, chạy tagged test của từng bài để chấm bài làm.

## Có cần database hoặc Redis không?

Bốn lesson modules và capstone không cần PostgreSQL/Redis. Một số HTTP tests cần mở local socket. Phần [integrations](integrations/README.md) có dependencies riêng: PostgreSQL dùng container riêng, Redis dùng miniredis trong tests. Database module cần Go 1.25.7+.

Model giúp hiểu một cơ chế. Muốn kiểm tra SQL/protocol thật, chạy integration tương ứng. Đọc verification để biết phần nào đã thực sự chạy.
