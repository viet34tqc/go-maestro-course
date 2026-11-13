# Session 054 — Bài tập: Tenant và capability routing

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ResolveFirst(names []string, providers map[string]any) (Reader, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ResolveFirst chỉ được xét provider đầu tiên, nên provider sau hỗ trợ Reader không phải lý do để fallback. Với ResolveAll có sẵn, bạn cần kiểm tra nó giữ thứ tự và bỏ provider thiếu hoặc không hỗ trợ theo đúng quy tắc của bài.
2. **Giải thích:** Provider đầu tiên không có Reader nhưng provider thứ hai có. Tại sao endpoint first-provider phải báo lỗi trong khi aggregate endpoint vẫn có thể thành công? Cho một ví dụ cụ thể và cách kiểm tra.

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

var ErrMissing = errors.New("provider missing")
var ErrCapability = errors.New("capability unsupported")

type Reader interface{ Read() string }
type Provider string

func (p Provider) Read() string { return string(p) }
func ResolveFirst(names []string, providers map[string]any) (Reader, error) {
	panic("exercise not implemented")
}
func ResolveAll(names []string, providers map[string]any) ([]Reader, error) {
	out := []Reader{}
	registered := false
	for _, name := range names {
		p, ok := providers[name]
		if !ok {
			continue
		}
		registered = true
		if r, ok := p.(Reader); ok {
			out = append(out, r)
		}
	}
	if !registered {
		return nil, ErrMissing
	}
	if len(out) == 0 {
		return nil, ErrCapability
	}
	return out, nil
}

func main() {
	r, err := ResolveFirst([]string{"ao"}, map[string]any{"ao": Provider("AO")})
	fmt.Println(r.Read(), err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
