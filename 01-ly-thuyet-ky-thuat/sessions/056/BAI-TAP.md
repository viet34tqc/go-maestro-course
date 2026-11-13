# Session 056 — Bài tập: Server-side sessions và refresh coordination

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. SaveRotation chỉ được lưu khi expected khớp version hiện tại, token không rỗng và các thời hạn còn hợp lệ tại now. Nếu một lần lưu mới đã tăng version, lần ghi dùng version cũ phải bị chặn để token mới còn nguyên.
2. **Giải thích:** Hai pods cùng refresh; lease pod A hết hạn, pod B refresh và lưu trước. CAS giải quyết mọi rủi ro chưa? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Second
)

type Session struct {
	Version int
	Token   string
	Expires time.Time
}
type SessionStore struct {
	mu      sync.Mutex
	Current Session
}

func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	panic("exercise not implemented")
}

func main() {
	now := time.Unix(0, 0)
	s := &SessionStore{}
	fmt.Println(SaveRotation(s, 0, "new", now.Add(time.Minute), now), s.Current.Version)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
