# Session 077 — Lời giải: OAuth2/OIDC, Keycloak và server sessions

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func(s *PendingStore) Consume(state string, now time.Time)(Pending,bool)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.values[state]
	delete(s.values, state)
	if !ok || !now.Before(p.Expires) {
		return Pending{}, false
	}
	return p, true
}
```

Consume lấy và xóa entry dưới cùng mutex để hai goroutine không cùng nhận một pending login. Entry đã hết hạn cũng bị xóa, nhưng chỉ entry tồn tại với now còn trước Expires mới được trả thành công. Việc coi now==Expires là hết hạn giúp callback không dùng thêm một lần đúng ở mép thời gian. Hàm này chỉ bảo vệ dữ liệu pending, nên token vẫn cần được OIDC library kiểm tra sau đó.


## Đáp án bài tập 2

**Câu hỏi:** Hai replicas GET state rồi DEL riêng; tại sao cả hai callback có thể thành công?

Hai lệnh GET có thể đều chạy trước lệnh DEL đầu tiên, nên cả hai replica đọc được cùng pending state và tiếp tục callback. Lấy rồi xóa phải là một thao tác nguyên tử, chẳng hạn GETDEL với TTL phù hợp, để chỉ một bên nhận entry. Đồng thời cần kiểm tra thời hạn và gắn lần login với browser đã khởi tạo.

Dù consume chỉ thành công một lần, ứng dụng vẫn phải xác minh token bằng thư viện OIDC. State không thay chữ ký, issuer, audience hoặc nonce, còn PKCE verifier phải được dùng đúng lúc đổi code. Test hai callback tranh cùng state kiểm tra atomicity; kiểm tra flow với IdP thật mới chứng minh các phần login phối hợp đúng.

## Đáp án bài tập 3 — Đoán kết quả

```text
true false
```

Lần Consume đầu lấy entry còn hạn rồi xóa nó, nên trả true. Lần thứ hai không còn entry nên trả false.

## Đáp án bài tập 4 — Tìm lỗi

Xóa cookie chỉ khiến browser quên mã session. Cần xóa hoặc vô hiệu session trong Redis để cookie cũ không dùng lại được. Nếu yêu cầu logout khỏi SSO, thực hiện flow logout của IdP và xử lý token theo khả năng của IdP. Test cookie đã giữ lại bị từ chối sau logout; kiểm tra SSO riêng qua browser.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session077

go 1.25.0
```

### `main.go`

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
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.values[state]
	delete(s.values, state)
	if !ok || !now.Before(p.Expires) {
		return Pending{}, false
	}
	return p, true
}
func main() {
	s := NewPendingStore()
	now := time.Unix(0, 0)
	s.Put("opaque", Pending{Expires: now.Add(time.Minute)})
	_, a := s.Consume("opaque", now)
	_, b := s.Consume("opaque", now)
	fmt.Println(a, b)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"sync"
	"testing"
	"time"
)

func TestConsume(t *testing.T) {
	s := NewPendingStore()
	if _, ok := s.Consume("missing", time.Unix(0, 0)); ok {
		t.Fatal("missing accepted")
	}
	now := time.Unix(0, 0)
	s.Put("a", Pending{Verifier: "v", Nonce: "n", Expires: now.Add(time.Minute)})
	p, ok := s.Consume("a", now)
	if !ok || p.Verifier != "v" {
		t.Fatal(p, ok)
	}
	if _, ok := s.Consume("a", now); ok {
		t.Fatal("replay")
	}
	s.Put("b", Pending{Expires: now})
	if _, ok := s.Consume("b", now); ok {
		t.Fatal("expiry boundary")
	}
}
func TestSingleWinner(t *testing.T) {
	s := NewPendingStore()
	s.Put("a", Pending{Expires: time.Unix(100, 0)})
	var wg sync.WaitGroup
	wins := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, ok := s.Consume("a", time.Unix(0, 0)); wins <- ok }()
	}
	wg.Wait()
	close(wins)
	n := 0
	for ok := range wins {
		if ok {
			n++
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
