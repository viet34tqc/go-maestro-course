# Session 042 — Bài tập: Database pools, migrations và transactions

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Transfer(l *Ledger, from, to string, amount int64) error
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu l là nil hoặc schema chưa ở version 1, Transfer phải trả lỗi. Khi chuyển tiền, amount phải dương và from/to phải là hai tài khoản khác nhau có tồn tại.
- Không được chuyển nhiều hơn số dư nguồn hoặc cộng vượt int64 ở tài khoản đích. Nếu bất kỳ kiểm tra nào thất bại, cả hai số dư phải giữ nguyên.
- Khi hợp lệ, trừ nguồn và cộng đích trong cùng vùng khóa để các lần gọi đồng thời không làm mất cập nhật. Migrate phải đi theo thứ tự phiên bản; chạy lại cùng version không tạo thay đổi mới.


### Bài tập 2 — Giải thích

Pool 100 kết nối có luôn nhanh hơn 10 không? Kiểm tra rollback và migration thật trên PostgreSQL thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../042/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
l.balances[from] -= amount
if l.balances[to] > maxInt64-amount {
	return errOverflow
}
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"errors"
	"fmt"
	"sync"
)

// Ledger is an in-memory teaching model, not database/sql or PostgreSQL.
type Ledger struct {
	mu       sync.Mutex
	balances map[string]int64
	version  int
}

func NewLedger(b map[string]int64) *Ledger {
	copy := make(map[string]int64, len(b))
	for k, v := range b {
		copy[k] = v
	}
	return &Ledger{balances: copy}
}
func (l *Ledger) Migrate(version int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if version < l.version || version > l.version+1 {
		return errors.New("invalid migration order")
	}
	l.version = version
	return nil
}
func (l *Ledger) Balance(id string) int64                     { l.mu.Lock(); defer l.mu.Unlock(); return l.balances[id] }
func Transfer(l *Ledger, from, to string, amount int64) error { panic("exercise not implemented") }
func main() {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	_ = l.Migrate(1)
	fmt.Println(Transfer(l, "a", "b", 25), l.Balance("a"), l.Balance("b"))
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
