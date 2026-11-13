# Session 062 — Bài tập: Request coalescing và distributed leases

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Start(g *Group, key string, fetch func() (string, error)) *Flight` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Khi fetch cùng key còn chạy, các caller phải nhận cùng Flight và mọi người đợi đều phải đọc được kết quả. Sau completion, Group không được giữ kết quả như cache. Với phần lease, quyền hết TTL có thể được lấy lại nhưng chủ cũ không được xóa lease mà chủ mới đang giữ.
2. **Giải thích:** Lease A hết hạn rồi B acquire. A chạy xong gọi DEL key. Điều gì sai, và owner token đã đủ bảo đảm exactly-once chưa? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Flight struct {
	done  chan struct{}
	value string
	err   error
}

func (f *Flight) Wait() (string, error) { <-f.done; return f.value, f.err }

type Group struct {
	mu     sync.Mutex
	active map[string]*Flight
}

// Start coalesces only in this process; fetch owns its execution timeout.
func Start(g *Group, key string, fetch func() (string, error)) *Flight {
	panic("exercise not implemented")
}

type Lease struct {
	Owner string
	Until time.Time
}

func (l *Lease) Acquire(owner string, ttl time.Duration, now time.Time) bool {
	if owner == "" || ttl <= 0 || now.Before(l.Until) {
		return false
	}
	l.Owner = owner
	l.Until = now.Add(ttl)
	return true
}
func (l *Lease) Release(owner string) bool {
	if owner == "" || owner != l.Owner {
		return false
	}
	l.Owner = ""
	l.Until = time.Time{}
	return true
}

func main() {
	g := &Group{}
	v, err := Start(g, "tenant:user:device", func() (string, error) { return "snapshot", nil }).Wait()
	fmt.Println(v, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
