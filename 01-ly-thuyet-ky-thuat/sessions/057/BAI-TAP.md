# Session 057 — Bài tập: Bounded fan-out và partial success

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. FanOut cần giữ thứ tự input và giữ lỗi riêng của từng job ngay cả khi job khác thành công. Limit bằng 0 phải báo lỗi, context đã hủy không được khởi chạy job, và số job thực sự chạy cùng lúc không được vượt limit.
2. **Giải thích:** Ba provider trả success, timeout và empty success. Response nên biểu diễn thế nào? Vì sao empty success khác timeout? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Job func(context.Context) (string, error)
type Result struct {
	Value string
	Err   error
}

func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error) {
	panic("exercise not implemented")
}

func main() {
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "ok", nil }}, 2)
	fmt.Println(r[0].Value, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
