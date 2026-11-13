# Session 060 — Bài tập: Shared resource loader và projection

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. LoadViews phải truyền đúng tenant/device và chỉ gọi fetch một lần cho cả hai góc nhìn. Kết quả cần copy tags, giữ lỗi upstream, đồng thời từ chối phạm vi rỗng trước khi gọi fetch.
2. **Giải thích:** Hai projections dùng cùng pointer vào raw map rồi một projection normalize tên bằng cách sửa map. Vì sao unit test từng projection có thể xanh nhưng cache bị lỗi? Cho một ví dụ cụ thể và cách kiểm tra.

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
	Name string
	Tags []string
	Rate int
}
type Summary struct {
	Name string
	Tags []string
}
type Fetch func(tenant, device string) (Snapshot, error)

func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error) {
	panic("exercise not implemented")
}

func main() {
	s, n, err := LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{"router", []string{"online"}, 100}, nil })
	fmt.Println(s, n, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
