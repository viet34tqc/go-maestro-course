# Session 073 — Bài tập: gRPC services, metadata và interceptors

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func MapError(ctx context.Context, err error) Code` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. MapError cần trả OK với lỗi nil, giữ NotFound cho ErrMissing đã wrap và dùng mã tương ứng cho deadline hoặc cancellation. Lỗi lạ chỉ được thành Internal với thông tin công khai an toàn, không làm lộ nội dung bí mật của lỗi gốc.
2. **Giải thích:** ErrMissing được wrap lại rồi bị đổi thành Internal. Nên bỏ wrapping ở handler hay sửa mapper? Vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Mapper dùng `if err==ErrMissing`. Adapter mới giữ lỗi gốc bằng `%w`, nhưng client bắt đầu nhận Internal. Sửa cách nhận lỗi thế nào mà vẫn giữ thông tin để debug? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type Code string

func MapError(ctx context.Context, err error) Code { panic("exercise not implemented") }
func main()                                        { fmt.Println(MapError(context.Background(), fmt.Errorf("lookup: %w", ErrMissing))) }

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
