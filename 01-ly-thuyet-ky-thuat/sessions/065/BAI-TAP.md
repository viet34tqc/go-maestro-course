# Session 065 — Bài tập: Structured upstream errors và semantic retry

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. RetryUpstream cần tìm được lỗi có kiểu qua wrapping bằng errors.As và chỉ cho thử lại khi thao tác lặp an toàn, còn số lần và lỗi cho phép retry. HTTP status hoặc chuỗi lỗi không được tự quyết định retry, còn lỗi có pointer typed nil không được làm hàm panic.
2. **Giải thích:** Adapter nhận 503 với business code quota_exhausted và policy không retry. Handler thấy 503 nên retry ba lần. Lỗi nơi hai phần trao đổi dữ liệu nằm ở đâu? Cho một ví dụ cụ thể và cách kiểm tra.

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

type UpstreamError struct {
	Provider, Code            string
	Status                    int
	Retryable, OutcomeUnknown bool
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s: %s (%d)", e.Provider, e.Code, e.Status)
}
func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

func main() {
	err := fmt.Errorf("adapter: %w", &UpstreamError{"ao", "busy", 503, true, false})
	fmt.Println(RetryUpstream(err, true, 1, 3))
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
