# Session 078 — Bài tập: Authorino, API keys và RBAC

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Authorize(id Identity, resource Resource, permission string) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Authorize chỉ được xét quyền khi tenant đã xác minh có giá trị và khớp tenant của tài nguyên. Viewer chỉ read, operator read hoặc reboot trong cùng tenant, còn role hoặc permission lạ phải bị từ chối mặc định.
2. **Giải thích:** Operator tenant a gửi header tenant b để truy cập tài nguyên b. Policy phải dùng tenant nào, và vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Policy có `if role=="operator" {return nil}` trước bước so tenant. Operator a đọc được tài nguyên b. Cần đổi thứ tự kiểm tra thế nào để mọi role đều bị giới hạn trong tenant? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

type Identity struct {
	Tenant string
	Roles  []string
}
type Resource struct{ Tenant string }

func Authorize(id Identity, resource Resource, permission string) error {
	panic("exercise not implemented")
}
func main() { fmt.Println(Authorize(Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot")) }

var (
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
