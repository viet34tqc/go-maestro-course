# Session 082 — Bài tập: Codegen, Compose, CI và Kubernetes deployment

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(g *Gate) Drain(ctx context.Context) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Drain phải đóng cửa nhận request mới trước khi chờ nhưng vẫn cho request cũ Leave để hoàn tất. Hủy lúc chờ cần trả lỗi context và vẫn chặn Enter, còn gọi Drain lặp lại không được đóng done lần thứ hai.
2. **Giải thích:** Đặt readiness=false rồi kill process ngay có bảo vệ request đang chạy không? Vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Drain gọi `close(done)` mỗi lần thấy active=0. Shutdown lần hai panic do channel đã đóng. Phần nào được đóng done, và làm sao bảo đảm chỉ đóng một lần? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	active   int
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return false
	}
	g.active++
	return true
}
func (g *Gate) Leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == 0 {
		panic("unbalanced Leave")
	}
	g.active--
	if g.draining && g.active == 0 {
		close(g.done)
	}
}
func (g *Gate) Drain(ctx context.Context) error { panic("exercise not implemented") }
func main()                                     { g := NewGate(); _ = g.Drain(context.Background()); fmt.Println(g.Enter()) }

var (
	_ = context.Background
	_ = fmt.Sprint
	_ = sync.Mutex{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
