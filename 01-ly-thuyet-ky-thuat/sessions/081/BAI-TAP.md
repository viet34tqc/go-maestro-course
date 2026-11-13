# Session 081 — Bài tập: OpenTelemetry, Prometheus và observability

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(r *Recorder) Observe(method string,status int) string` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Observe cần đưa method và status về các nhóm hữu hạn, để một nghìn device path không tạo một nghìn series. Khi được gọi đồng thời, Recorder không được race và phải đếm chính xác tổng số lần quan sát.
2. **Giải thích:** Thêm device_id vào label của histogram giúp tìm từng thiết bị, nhưng sẽ tốn gì khi số thiết bị tăng? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Client helper tạo `context.Background()` trước khi gọi upstream. Root trace có dữ liệu nhưng upstream dùng trace ID khác. Phải truyền context nào và kiểm tra liên kết span ra sao? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"fmt"
	"net/http"
	"sync"
)

type Recorder struct {
	mu     sync.Mutex
	Counts map[string]int
}

func NewRecorder() *Recorder                                 { return &Recorder{Counts: map[string]int{}} }
func (r *Recorder) Observe(method string, status int) string { panic("exercise not implemented") }
func main()                                                  { r := NewRecorder(); fmt.Println(r.Observe("/devices/customer-secret", http.StatusOK)) }

var (
	_ = fmt.Sprint
	_ = http.StatusOK
	_ = sync.Mutex{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
