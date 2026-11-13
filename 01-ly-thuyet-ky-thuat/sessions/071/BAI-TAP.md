# Session 071 — Bài tập: Cách đọc và định hướng một Go repository

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Owner(path string) string` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Owner phải so nguyên segment để phân biệt core/pkg, infra và các core module đã biết. Đường dẫn lạ hoặc chứa parent path phải trả unknown, còn accessory không được nhận nhầm là access.
2. **Giải thích:** Broadband trả dữ liệu của tenant sai. Có nên chuyển ngay phần sửa vào infra/pkg chỉ vì nhiều service cùng dùng helper đó không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Hàm phân loại dùng `strings.HasPrefix(path,"modules/core/access")`. Đường dẫn `modules/core/accessory/a.go` cũng bị coi là access. Vì sao sai, và cần đổi điều kiện thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"fmt"
	"strings"
)

func Owner(path string) string { panic("exercise not implemented") }
func main()                    { fmt.Println(Owner("modules/core/reporting/pb/reporting.proto")) }

var (
	_ = fmt.Sprint
	_ = strings.Split
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
