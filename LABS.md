# Hướng dẫn thực hành

## Môi trường

- Go 1.25.0 trở lên; phiên bản thực sự kiểm chứng ghi trong [VERIFICATION.md](VERIFICATION.md).
- Python 3.10 trở lên để chạy checker nội dung.
- GNU Make cho các commands tổng hợp; có thể chạy từng Go command trực tiếp nếu không có Make.
- Race detector cần environment được Go hỗ trợ cùng C compiler/CGO tương ứng.
- Offline labs không dùng external Go modules và không cần PostgreSQL, Redis, Envoy hay tài khoản provider. Một số bài minh họa HTTP bằng test doubles hoặc local test server; các integration steps thật được phân biệt trong lesson.

## Cấu trúc một bài

Ví dụ bài A05:

```text
01-go-idioms/
  lessons/a05.md            Lý thuyết, ví dụ và đề bài
  answers/a05.md            Đáp án và giải thích
  labs/a05/                 Code mẫu và reference solution, tests mặc định
  exercises/a05/            Starter và acceptance tests có tag exercise
```

Đọc bài trước, sau đó chạy lab. Nếu code mẫu không có `main`, commands `go test -v`/Example tests là cách thực thi đầy đủ, không phải yêu cầu tự đoán cách nối snippets.

## Chạy code mẫu

Từ thư mục bộ học liệu:

```bash
cd ~/Desktop/go-maestro-course/01-go-idioms
GOWORK=off go test -v ./labs/a05
```

Từ root course, `make examples` chạy main program hoặc asserted Go Example của cả 82 bài. Default tests còn kiểm tra edge cases ngoài happy-path sample.

`GOWORK=off` bảo đảm Go dùng module của phần học, không lấy nhầm workspace đang mở trong IDE. Lệnh `go test ./...` cần chạy bên trong một trong bốn lesson modules hoặc capstone module, không chạy trực tiếp tại root bộ học liệu.

## Làm bài tập

Mở `lessons/a05.md` và `exercises/a05/exercise.go`. Đọc signature và acceptance criteria, rồi implement tại starter; không cần sửa tests.

```bash
cd ~/Desktop/go-maestro-course/01-go-idioms
GOWORK=off go test -tags exercise -count=1 ./exercises/a05
```

Trước khi implement, lệnh này phải fail vì starter chưa hoàn thành. Nếu lỗi là compile/setup thay vì behavior của bài chưa làm, cần sửa môi trường hoặc code vừa chỉnh trước; đó không phải acceptance result mong muốn. Khi hoàn thành, cùng lệnh phải pass.

Mỗi bài còn có reasoning exercise: viết câu trả lời, dự đoán output/failure hoặc giải thích tradeoff trước khi mở answer file. Đáp án code đầy đủ ở `labs/<id>` và phần giải thích ở `answers/<id>.md`.

## Kiểm tra toàn bộ

```bash
cd ~/Desktop/go-maestro-course
make check
make race
```

`make check`: cấu trúc nội dung, local links, code fences, Go formatting, vet, default tests và kiểm tra reference solutions với acceptance suites trong bản sao tạm. `make race`: reference tests với race detector. Hai lệnh này không chứng minh starter của người học đã làm xong; bản sao tạm được dùng để không sửa bài làm của bạn.

`make solutions` chạy riêng bước copy reference implementations vào các exercise packages trong thư mục tạm và chạy tagged acceptance tests. Module-local import prefix cũng được chuyển từ `labs/<id>/` sang `exercises/<id>/` khi di chuyển package, để giữ đúng Go `internal` boundary (đặc biệt B01); không thay đổi logic của đáp án. Nó kiểm tra đáp án thực sự thỏa đề bài, ngoài việc pass tests của chính lab. Embedded fixtures (chẳng hạn JSON cho go:embed ở B22) cũng được copy cùng source; acceptance tests của student được giữ nguyên. Original starter và bài làm của bạn không bị ghi đè.

Khi bộ bài tập còn nguyên bản, người biên soạn dùng:

```bash
make exercise-contracts
```

Command này kiểm tra acceptance suites của toàn bộ starters đang **fail có ý nghĩa**. Sau khi bạn giải bài tập, một số suites pass là đúng; khi đó không dùng command này như quality gate cho tiến độ học cá nhân. Chạy trực tiếp tests cho từng bài đã làm.

## Tooling ngoài offline labs

Các commands như golangci-lint, govulncheck, Docker, PostgreSQL integration và Envoy/xDS validation có thể cần cài đặt/network. Lessons ghi riêng prerequisites, expected behavior và verification boundary. Chỉ [VERIFICATION.md](VERIFICATION.md) là báo cáo checks thực sự đã chạy trên bản học liệu được gửi.

## Cách tự đánh giá

Một bài chưa hoàn tất chỉ vì reference solution chạy được. Bạn cần giải thích được invariant, tự làm coding exercise pass, trả lời reasoning exercise và chỉ ra ít nhất một tình huống không nên dùng kỹ thuật đó. Với simulations, nêu được guarantee nào chưa được kiểm chứng trên infrastructure thật.

## Nội dung bổ sung

Dùng [learning path](LEARNING-PATH.md) để học A17–A23 trước những idioms cần chúng. B14–B16 là prerequisites cho concurrency nâng cao. Các bài mới có predict-output và debug exercises kèm đáp án. Xem [crosswalk](OUTLINE-CROSSWALK.md) nếu bắt đầu từ danh sách 50 mục.

```bash
make capstone
make integrations
```

Target thứ nhất chạy application tests trong capstone module. Target thứ hai chạy hai optional modules có external libraries; PostgreSQL test có thể skip khi chưa cấu hình DSN. Đọc [integration guide](integrations/README.md) và không tính skipped tests là actual infrastructure verification. Local HTTP tests cần quyền mở loopback sockets.
