# Session 063 — Bài tập: Caller và shared-work contexts

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Nếu caller hủy trong lúc chờ, SharedFetch phải trả về sớm mà không hủy read đang dùng work context riêng. Read đó vẫn phải có deadline hữu hạn; budget bằng 0 cần báo lỗi và caller đã hủy trước lúc gọi không được bắt đầu fetch.
2. **Giải thích:** Leader disconnect trong khi hai followers còn đợi snapshot. Nên hủy fetch ngay không? Có được dùng cùng cách cho thao tác đổi mật khẩu? Cho một ví dụ cụ thể và cách kiểm tra.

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
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

type Fetch func(context.Context) (string, error)
type fetchResult struct {
	v   string
	err error
}

func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
