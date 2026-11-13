# Session 077 — Bài tập: OAuth2/OIDC, Keycloak và server sessions

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(s *PendingStore) Consume(state string, now time.Time)(Pending,bool)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Consume chỉ được trả thành công một lần cho mỗi state; state thiếu, dùng lại hoặc đúng thời điểm now==Expires đều không hợp lệ. Khi hai goroutine tranh cùng state, chỉ một goroutine được nhận Pending.
2. **Giải thích:** Hai replica cùng GET state rồi DEL bằng hai lệnh riêng. Vì sao cả hai callback có thể được nhận? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Logout chỉ gọi `http.SetCookie` với MaxAge=-1 rồi trả 200. UI có thể đăng nhập lại qua SSO; session Redis cũ vẫn dùng được nếu giữ cookie. Còn phải kết thúc những phiên nào và kiểm tra ra sao? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Pending struct {
	Verifier, Nonce string
	Expires         time.Time
}
type PendingStore struct {
	mu     sync.Mutex
	values map[string]Pending
}

func NewPendingStore() *PendingStore { return &PendingStore{values: map[string]Pending{}} }
func (s *PendingStore) Put(state string, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[state] = p
}
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	panic("exercise not implemented")
}
func main() {
	s := NewPendingStore()
	now := time.Unix(0, 0)
	s.Put("opaque", Pending{Expires: now.Add(time.Minute)})
	_, a := s.Consume("opaque", now)
	_, b := s.Consume("opaque", now)
	fmt.Println(a, b)
}

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Now
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
