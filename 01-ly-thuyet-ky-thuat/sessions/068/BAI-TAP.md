# Session 068 — Bài tập: Realtime connection lifecycle

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Forward(ctx context.Context, in <-chan string, out chan<- string) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Forward cần giữ thứ tự event và đóng output khi input đã kết thúc. Nếu không có người đọc output, việc hủy context phải giúp lời gọi đang chờ gửi thoát thay vì giữ goroutine mãi.
2. **Giải thích:** Downstream ngừng đọc trong lúc pump đang gửi. Cancel có giải phóng goroutine không? Ai đóng output và ai đóng input? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

// Forward models a stream pump, not WebSocket framing or reconnect delivery.
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	panic("exercise not implemented")
}

func main() {
	in := make(chan string, 1)
	out := make(chan string, 1)
	in <- "event"
	close(in)
	err := Forward(context.Background(), in, out)
	fmt.Println(<-out, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
