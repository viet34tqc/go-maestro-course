# Session 056 — Lời giải: Server-side sessions và refresh coordination

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Current.Version != expected || token == "" || !expiry.After(now) {
		return false
	}
	s.Current = Session{Version: expected + 1, Token: token, Expires: expiry}
	return true
}
```

SaveRotation chỉ thay store khi expected vẫn khớp version đang giữ và token cùng các thời hạn đều hợp lệ tại now. Nếu một writer khác đã lưu trước, version đổi khiến lần ghi cũ trả false mà không chạm token mới. Lần ghi được nhận cập nhật token, expiry và version cùng nhau trong mô hình của bài. Với storage thật, chính phép so và ghi này phải nguyên tử; gọi CAS trong code không tự khiến hai thao tác mạng tách rời trở thành một.


## Đáp án bài tập 2

**Tình huống:** Hai pods cùng refresh; lease pod A hết hạn, pod B refresh và lưu trước. CAS giải quyết mọi rủi ro chưa?

CAS giải quyết việc ghi đè trong store, nhưng chưa giải quyết hết những gì đã xảy ra với IdP. Nếu B đã lưu version mới, A bị chặn khi ghi bằng version cũ; tuy nhiên A có thể đã gọi refresh và làm token ở IdP đổi trạng thái. Với refresh token rotation, lỗi đó không thể được hoàn tác chỉ bằng việc từ chối lần save của A.

Cần đọc lại session sau khi lấy khóa, hiểu quy tắc refresh của IdP và đặt thời hạn khóa phù hợp với công việc. Lease hết hạn không dừng chủ cũ, nên owner token khi release chỉ ngăn xóa khóa mới; nơi ghi còn phải kiểm tra version hoặc fencing nếu cần chặn ghi muộn. Khi kết quả refresh còn mơ hồ, không retry mù mà phải xử lý theo khả năng kiểm tra và khôi phục của IdP.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session056

go 1.25.0
```

### `main.go`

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
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Current.Version != expected || token == "" || !expiry.After(now) {
		return false
	}
	s.Current = Session{Version: expected + 1, Token: token, Expires: expiry}
	return true
}

func main() {
	now := time.Unix(0, 0)
	s := &SessionStore{}
	fmt.Println(SaveRotation(s, 0, "new", now.Add(time.Minute), now), s.Current.Version)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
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

func TestContracts(t *testing.T) {
	now := time.Unix(100, 0)
	s := &SessionStore{}
	if !SaveRotation(s, 0, "new", now.Add(time.Minute), now) {
		t.Fatal("rotation rejected")
	}
	if SaveRotation(s, 0, "stale", now.Add(time.Minute), now) {
		t.Fatal("stale writer won")
	}
	if SaveRotation(s, 1, "expired", now, now) {
		t.Fatal("expired accepted")
	}
	if SaveRotation(s, 1, "", now.Add(time.Minute), now) {
		t.Fatal("empty token accepted")
	}
	if s.Current.Token != "new" || s.Current.Version != 1 {
		t.Fatal(s.Current)
	}
	concurrent := &SessionStore{}
	wins := make(chan bool, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() { defer wg.Done(); wins <- SaveRotation(concurrent, 0, "winner", now.Add(time.Minute), now) }()
	}
	wg.Wait()
	close(wins)
	count := 0
	for won := range wins {
		if won {
			count++
		}
	}
	if count != 1 || concurrent.Current.Version != 1 {
		t.Fatal("CAS has multiple winners", count)
	}

}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
