# Session 052 — Bài tập: Ports, adapters và anti-corruption layer

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func MapDevice(raw UpstreamDevice) (Device, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. MapDevice chỉ tạo Device khi ID có giá trị và rate đọc được thành số nguyên không âm. Số 0 vẫn hợp lệ; số âm, chuỗi không phải số hoặc ID thiếu đều phải dẫn tới lỗi.
2. **Giải thích:** Provider A trả rate="unknown", provider B trả 0. Có được normalize cả hai thành zero để UI đơn giản hơn? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strconv.Atoi
)

type UpstreamDevice struct {
	ID   string
	Rate string
}
type Device struct {
	ID       string
	RateMbps int
}

func MapDevice(raw UpstreamDevice) (Device, error) {
	panic("exercise not implemented")
}

func main() { d, err := MapDevice(UpstreamDevice{"r1", "100"}); fmt.Println(d, err) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
