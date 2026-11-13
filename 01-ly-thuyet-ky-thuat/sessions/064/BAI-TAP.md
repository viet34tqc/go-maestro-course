# Session 064 — Bài tập: Typed view, raw JSON và data fidelity

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodeFlag(raw []byte) (OptionalBool, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Kết quả DecodeFlag phải giữ khác biệt giữa thuộc tính thiếu, null, false và true để bước cập nhật không phải đoán ý client. Hàm phải trả lỗi khi JSON không phải object, khi enabled là string hoặc number, hoặc khi JSON sai cú pháp.
2. **Giải thích:** PATCH {} và {"enabled":false} đều decode bool zero. Nếu handler luôn lưu false, bug gì xuất hiện? Null nên hiểu thế nào? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
)

type OptionalBool struct{ Present, Null, Value bool }

func DecodeFlag(raw []byte) (OptionalBool, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := DecodeFlag([]byte(`{"enabled":false}`))
	fmt.Println(v.Present, v.Null, v.Value, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
