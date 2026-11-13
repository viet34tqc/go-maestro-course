# Session 045 — Lời giải: Write idempotency, concurrency và outbox

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func (s *Store) Apply(w Write) (Result, error)
```

Apply kiểm tra tenant, key và Expected rồi tính fingerprint, tức dấu nhận dạng từ Expected cùng Payload. Giữ một mutex cho toàn bộ phần kiểm tra và cập nhật. Trước hết tra cặp tenant/key trong seen: nếu đã có cùng fingerprint, trả Result đã lưu ngay; nếu fingerprint khác, trả ErrConflict.

Chỉ với key mới, đọc state hiện tại của tenant và so Version với Expected. Nếu khớp, tạo Result có version tăng một, cập nhật state, lưu kết quả chống trùng rồi append event trước khi nhả khóa. Cách này làm nhiều replay đồng thời chỉ tạo một event. Events phải trả bản sao slice để người gọi không sửa được outbox bên trong Store. Toàn bộ bảo đảm ở đây chỉ nằm trong một tiến trình; muốn giữ qua sự cố phải dùng DB transaction và outbox thật.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b25
```

## Đáp án bài tập 2

Nếu commit dữ liệu rồi mới gửi event tới broker, tiến trình có thể chết giữa hai bước. Dữ liệu đã được ghi nhưng event chưa được gửi và không còn gì để nhắc phải gửi lại. Durable outbox giải quyết bằng cách ghi dữ liệu cùng bản ghi sự kiện trong một DB transaction, rồi để publisher đọc outbox và gửi sau.

Publisher vẫn có thể gửi thành công rồi chết trước khi đánh dấu đã gửi. Lần chạy tiếp theo sẽ gửi lại event đó, nên consumer cần chống xử lý trùng theo ID sự kiện. Mutex và map trong lab không cung cấp tính bền vững này; chúng chỉ mô phỏng việc state, kết quả chống trùng và event được đổi cùng nhau trong bộ nhớ.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true 1`.

Lần đầu tăng version của tenant a lên 1 và tạo một event. Lần thứ hai dùng key mới nhưng Expected vẫn là 0 nên xung đột; không có event thứ hai được thêm.

## Đáp án tìm và sửa lỗi

Đổi cách ghép hai thao tác: ghi state và bản ghi outbox trong cùng transaction, thay vì commit rồi mới gọi broker.Publish như fragment. Test lỗi sau bước ghi đầu phải cho thấy cả state lẫn event đều chưa được commit. Với publisher, mô phỏng gửi xong nhưng chưa đánh dấu để kiểm tra consumer vẫn chống xử lý trùng.

Bạn có thể đối chiếu [bài học](../045/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session045

go 1.25.0
```

### `main.go`

```go
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var ErrConflict = errors.New("conflict")

type Write struct {
	Tenant, Key, Payload string
	Expected             int64
}
type Result struct {
	Version int64
	Payload string
}
type recordKey struct{ tenant, key string }
type cached struct {
	fingerprint [32]byte
	result      Result
}
type Event struct {
	Tenant  string
	Version int64
	Payload string
}
type Store struct {
	mu     sync.Mutex
	state  map[string]Result
	seen   map[recordKey]cached
	outbox []Event
}

func (s *Store) Events() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.outbox...)
}

func (s *Store) Apply(w Write) (Result, error) {
	if strings.TrimSpace(w.Tenant) == "" || strings.TrimSpace(w.Key) == "" || w.Expected < 0 {
		return Result{}, errors.New("invalid write")
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", w.Expected, w.Payload)))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		s.state = make(map[string]Result)
		s.seen = make(map[recordKey]cached)
	}
	key := recordKey{w.Tenant, w.Key}
	if old, ok := s.seen[key]; ok {
		if old.fingerprint != fingerprint {
			return Result{}, ErrConflict
		}
		return old.result, nil
	}
	current := s.state[w.Tenant]
	if current.Version != w.Expected {
		return Result{}, ErrConflict
	}
	result := Result{Version: current.Version + 1, Payload: w.Payload}
	s.state[w.Tenant] = result
	s.seen[key] = cached{fingerprint, result}
	s.outbox = append(s.outbox, Event{w.Tenant, result.Version, w.Payload})
	return result, nil
}

func main() {
	var s Store
	w := Write{"acme", "key-1", "enabled", 0}
	first, err := s.Apply(w)
	retry, _ := s.Apply(w)
	fmt.Println(first.Version, retry.Version, len(s.Events()), err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"errors"
	"sync"
	"testing"
)

func TestApply(t *testing.T) {
	var s Store
	w := Write{"a", "k", "on", 0}
	var wg sync.WaitGroup
	results := make(chan Result, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := s.Apply(w)
			if err != nil {
				t.Error(err)
			}
			results <- r
		}()
	}
	wg.Wait()
	close(results)
	for r := range results {
		if r.Version != 1 {
			t.Fatal(r)
		}
	}
	if len(s.Events()) != 1 {
		t.Fatal("duplicate event")
	}
	if _, err := s.Apply(Write{"a", "k", "changed", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err := s.Apply(Write{"a", "other", "lost", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	r, err := s.Apply(Write{"b", "k", "on", 0})
	if r.Version != 1 || err != nil {
		t.Fatal(r, err)
	}
	r, err = s.Apply(Write{"a", "next", "off", 1})
	if r.Version != 2 || err != nil {
		t.Fatal(r, err)
	}
	// Replay must return original result even after newer state exists.
	r, err = s.Apply(w)
	if r.Version != 1 || r.Payload != "on" || err != nil {
		t.Fatal(r, err)
	}
	copy := s.Events()
	copy[0].Payload = "mutated"
	if s.Events()[0].Payload != "on" {
		t.Fatal("outbox alias")
	}
	for _, bad := range []Write{{"", "k", "x", 0}, {"a", "", "x", 0}, {"a", "k", "x", -1}} {
		if _, err := s.Apply(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
