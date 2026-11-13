# Session 058 — Bài tập: Resilience và failure budgets

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. GET có thể được thử lại khi lỗi tạm thời và còn số lần cho phép, nhưng POST có kết quả chưa xác định phải bị chặn nếu server không thực thi idempotency key. Khi đã có key được server khử trùng, hàm có thể cho thử lại theo điều kiện bài; hết budget hoặc lỗi lâu dài vẫn phải trả false.
2. **Giải thích:** POST provisioning timeout sau khi server nhận body. Có thể retry vì HTTP client báo context deadline exceeded không? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Failure struct{ Transient, OutcomeUnknown bool }

func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

var ErrCircuitOpen = errors.New("circuit open")

func main() { fmt.Println(ShouldRetry("POST", false, Failure{true, true}, 1, 3)) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
