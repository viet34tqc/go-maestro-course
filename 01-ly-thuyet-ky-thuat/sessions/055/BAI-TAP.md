# Session 055 — Bài tập: Trust boundary, AuthN và AuthZ

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Authorize phải từ chối khi Verifier báo token lỗi, danh tính khác tenant tài nguyên hoặc thiếu role cần có. Hàm chỉ được nhận danh tính đã xác minh có đúng tenant và đủ role, không dùng dữ liệu client tự khai để bù cho điều kiện thiếu.
2. **Giải thích:** Client gửi x-tenant-id=admin cùng session của tenant ordinary. Backend nên chọn header nào? Khi nào incoming metadata mới đáng tin? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Identity struct {
	Subject, Tenant string
	Roles           []string
}
type Verifier func(string) (Identity, error)

func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error) {
	panic("exercise not implemented")
}

func main() {
	id, err := Authorize("opaque", "t1", "read", func(string) (Identity, error) { return Identity{"u1", "t1", []string{"read"}}, nil })
	fmt.Println(id.Subject, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
