# Session 045 — Bài tập: Write idempotency, concurrency và outbox

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func (s *Store) Apply(w Write) (Result, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Store là mô hình trong bộ nhớ, không phải nơi lưu bền. Key chống trùng gồm tenant và key; fingerprint phải phản ánh cả Expected lẫn Payload.
- Nếu cùng key có nội dung trùng khớp, trả Result gốc ngay cả khi state đã có phiên bản mới hơn. Cùng key nhưng nội dung khác phải trả ErrConflict.
- Với key mới, Expected phải khớp version hiện tại. Một mutex phải giữ chung phần tra chống trùng, cập nhật state và append event để replay đồng thời không tạo thêm event.
- Events phải trả bản sao dữ liệu. Muốn bảo đảm qua sự cố tiến trình cần PostgreSQL transaction/outbox ở phần tích hợp, không chỉ mutex và map.


### Bài tập 2 — Giải thích

DB commit thành công nhưng tiến trình dừng trước khi gửi event tới broker thì chuyện gì xảy ra? Nếu publisher gửi xong rồi dừng trước khi đánh dấu đã gửi, điều gì có thể lặp lại?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../045/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
var s Store
_, _ = s.Apply(Write{"a","one","on",0})
_, err := s.Apply(Write{"a","two","off",0})
fmt.Println(errors.Is(err, ErrConflict), len(s.Events()))
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if err := tx.Commit(); err != nil {
	return err
}
if err := broker.Publish(event); err != nil {
	return err
}
return nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	var s Store
	w := Write{"acme", "key-1", "enabled", 0}
	first, err := s.Apply(w)
	retry, _ := s.Apply(w)
	fmt.Println(first.Version, retry.Version, len(s.Events()), err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = sha256.Sum256
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
	_ = sync.Once{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
