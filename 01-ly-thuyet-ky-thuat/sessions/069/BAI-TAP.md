# Session 069 — Bài tập: Control plane và data plane

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ApplySnapshot(p *Plane, next Snapshot) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ApplySnapshot chỉ được nhận version mới hơn bản đang dùng và phải lưu một bản copy của map. Nếu version cũ, path rỗng hoặc target rỗng, hàm cần trả lỗi mà không làm đổi cấu hình hiện tại.
2. **Giải thích:** Control plane nhận route trỏ tới cluster chưa tồn tại. Có nên publish để tiến version rồi sửa cluster sau? Data plane nên làm gì khi NACK? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Snapshot struct {
	Version int
	Routes  map[string]string
}
type Plane struct{ Active Snapshot }

// ApplySnapshot models validation before publication, not the xDS wire protocol.
func ApplySnapshot(p *Plane, next Snapshot) error {
	panic("exercise not implemented")
}

func main() {
	p := &Plane{}
	err := ApplySnapshot(p, Snapshot{1, map[string]string{"/v1": "backend"}})
	fmt.Println(p.Active.Routes["/v1"], err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
