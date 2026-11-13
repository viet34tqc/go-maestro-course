# Session 067 — Bài tập: Boundary và contract testing

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodeContract(raw []byte) (Request, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. DecodeContract phải nhận request hợp lệ và từ chối field lạ, JSON thứ hai, tenant thiếu, null hoặc limit ngoài 1 đến 100. Những kiểm tra này cần xảy ra trước khi caller nhận được Request để xử lý tiếp.
2. **Giải thích:** Consumer mới thêm optional field nhưng server cũ reject unknown field. Ai sai? quy tắc API đã thống nhất tests nên bắt gì? Cho một ví dụ cụ thể và cách kiểm tra.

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
	"io"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
)

type Request struct {
	Tenant string `json:"tenant"`
	Limit  int    `json:"limit"`
}

func DecodeContract(raw []byte) (Request, error) {
	panic("exercise not implemented")
}

func main() { v, err := DecodeContract([]byte(`{"tenant":"t","limit":10}`)); fmt.Println(v, err) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
