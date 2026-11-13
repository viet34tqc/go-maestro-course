# Session 013 — Bài tập: Constructors, encapsulation, DI và identity

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewRegistry, Register và Lookup. NewRegistry phải trả lỗi nếu clock là nil; Register phải trả lỗi nếu ID hoặc tên rỗng, hoặc nếu ID đã tồn tại. Khi gặp ID trùng, dữ liệu cũ cần được giữ nguyên thay vì bị ghi đè. CreatedAt của entry mới phải lấy từ clock đã được truyền vào, còn Lookup cần trả false khi không có ID.

   RegisterProvider nhận NamedProvider và lấy dữ liệu qua ID()/Name() thay vì truy cập các trường bên trong provider. Hàm này phải dùng cùng quy tắc từ chối ID trùng như Register. Nếu provider là interface nil, hàm cần trả lỗi vì không có thành phần để gọi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên dùng bảng tra toàn cục tự gọi time.Now? Nếu hai goroutine cùng Register một ID, bài này đang bảo đảm điều gì?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a04 contains an intentionally unfinished student exercise.
package a04

import (
	"time"
)

type Entry struct {
	Name      string
	CreatedAt time.Time
}
type Registry struct {
	clock   func() time.Time
	entries map[string]Entry
}

func NewRegistry(clock func() time.Time) (*Registry, error) {
	panic("exercise not implemented")
}
func (r *Registry) Register(id, name string) error {
	panic("exercise not implemented")
}
func (r *Registry) Lookup(id string) (Entry, bool) {
	panic("exercise not implemented")
}

// NamedProvider exposes stable registry identity without exposing provider storage.
type NamedProvider interface {
	ID() string
	Name() string
}
type provider struct {
	id   string
	name string
}

func (p *provider) ID() string   { return p.id }
func (p *provider) Name() string { return p.name }

var _ NamedProvider = (*provider)(nil)

func NewProvider(id, name string) NamedProvider { return &provider{id: id, name: name} }

func (r *Registry) RegisterProvider(p NamedProvider) error { panic("exercise not implemented") }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
