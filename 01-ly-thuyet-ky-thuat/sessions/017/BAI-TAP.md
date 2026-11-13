# Session 017 — Bài tập: Functional options và closures

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành WithTimeout, WithName và NewClient. Khi không có option thay đổi, client cần có timeout 1s và tên "default". WithTimeout phải trả lỗi nếu thời gian không dương, còn WithName phải trả lỗi nếu tên rỗng. NewClient cần kiểm tra từng option trước khi gọi và trả lỗi nếu gặp option nil.

   Các option được áp dụng theo đúng thứ tự bên gọi truyền vào. Nếu nhiều option hợp lệ cùng đổi một trường, giá trị được đặt sau cùng sẽ được giữ. Nếu có option trả lỗi, constructor phải trả nil cùng lỗi ấy, không trả một client mới chỉ được cấu hình một phần.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu hai option sửa cùng trường thì kết quả nào được giữ? Nếu option sau bị lỗi thì hàm trả client nào? Với chỉ hai trường cấu hình, có cần dùng tùy chọn bằng hàm không?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a06 contains an intentionally unfinished student exercise.
package a06

import (
	"time"
)

type Client struct {
	timeout time.Duration
	name    string
}
type Option func(*Client) error

func (c *Client) Timeout() time.Duration { return c.timeout }
func (c *Client) Name() string           { return c.name }

func WithTimeout(d time.Duration) Option {
	panic("exercise not implemented")
}
func WithName(name string) Option {
	panic("exercise not implemented")
}
func NewClient(opts ...Option) (*Client, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
