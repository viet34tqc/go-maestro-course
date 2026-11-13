# Session 066 — Bài tập: Strangler migration và compatibility

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Tenant pilot chỉ được gọi modern, còn tenant khác chỉ được gọi legacy. Nếu modern lỗi, RouteMigration phải giữ lỗi đó thay vì fallback; tenant rỗng phải bị từ chối trước khi một backend được gọi.
2. **Giải thích:** Có thể fallback sang legacy khi modern POST timeout để bảo đảm availability không? Rollback flag có phục hồi data chưa? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Backend func(string) (string, error)

func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := RouteMigration("pilot", "device", map[string]bool{"pilot": true}, func(string) (string, error) { return "old", nil }, func(string) (string, error) { return "new", nil })
	fmt.Println(v, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
