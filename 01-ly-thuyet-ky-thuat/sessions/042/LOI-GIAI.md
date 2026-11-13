# Session 042 — Lời giải: Database pools, migrations và transactions

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Transfer(l *Ledger,from,to string,amount int64)error
```

Transfer trước hết kiểm tra l khác nil, rồi khóa l.mu và đặt defer Unlock để toàn bộ lần chuyển dùng chung một vùng bảo vệ. Sau khi có khóa, yêu cầu schema đang ở version 1. Tiếp đó, hàm kiểm tra amount phải dương và from phải khác to. Hàm đọc số dư tài khoản nguồn vào a, số dư tài khoản đích vào b, đồng thời kiểm tra cả hai tài khoản đều tồn tại trong map.

Nếu thiếu tài khoản, a nhỏ hơn amount hoặc b lớn hơn maxInt64 trừ amount, trả lỗi ngay khi chưa sửa số dư nào. Chỉ khi tất cả kiểm tra đã qua mới ghi balances[from] = a - amount và balances[to] = b + amount. Vì khóa vẫn được giữ đến khi hàm trả về, lần chuyển khác không thể chen vào giữa bước đọc và ghi này. Migrate cũng cần khóa; nó cho phép giữ nguyên version hoặc tăng đúng một bước, còn nhảy bước hay quay lùi phải lỗi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b10
```

## Đáp án bài tập 2

Pool 100 kết nối không mặc nhiên nhanh hơn 10, vì DB có thể bị quá tải bởi nhiều truy vấn đồng thời. Hãy đo cả thời gian chờ lấy kết nối lẫn tải của DB để chọn giới hạn phù hợp.

Muốn kiểm tra rollback thật, dùng PostgreSQL: mở transaction, làm bước ghi đầu rồi cố ý khiến bước sau lỗi, rollback và đọc lại dữ liệu từ bên ngoài giao dịch. Kiểm tra migration bằng cách chạy đúng thứ tự, chạy lại cùng phiên bản và thử phiên bản không hợp lệ. Ledger chỉ là mô hình trong bộ nhớ; nó không kiểm chứng hành vi driver, khóa hoặc Commit của DB thật.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
75 25 true
75 25 false
```

Lần chuyển 25 đủ tiền nên hai số dư thành 75 và 25. Lần chuyển 200 bị từ chối và trả nguyên hai số dư ấy cùng false.

## Đáp án tìm và sửa lỗi

Dòng trừ số dư chạy trước kiểm tra overflow ở đích, nên nhánh lỗi vẫn làm mất tiền nguồn. Giữ cùng một khóa và kiểm tra mọi điều kiện trước khi sửa balances. Test phải lưu hai số dư ban đầu, gọi lần chuyển gây overflow rồi xác nhận cả hai số dư vẫn giữ nguyên.

Bạn có thể đối chiếu [bài học](../042/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session042

go 1.25.0
```

### `main.go`

```go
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
func (l *Ledger) Balance(id string) int64 { l.mu.Lock(); defer l.mu.Unlock(); return l.balances[id] }
func Transfer(l *Ledger, from, to string, amount int64) error {
	if l == nil {
		return errors.New("nil ledger")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.version != 1 {
		return errors.New("schema not ready")
	}
	if amount <= 0 || from == to {
		return errors.New("invalid transfer")
	}
	a, aok := l.balances[from]
	b, bok := l.balances[to]
	if !aok || !bok || a < amount || b > int64(^uint64(0)>>1)-amount {
		return errors.New("invalid accounts or funds")
	}
	l.balances[from] = a - amount
	l.balances[to] = b + amount
	return nil
}
func main() {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	_ = l.Migrate(1)
	fmt.Println(Transfer(l, "a", "b", 25), l.Balance("a"), l.Balance("b"))
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"math"
	"sync"
	"testing"
)

func TestTransfer(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	if err := Transfer(l, "a", "b", 1); err == nil {
		t.Fatal("schema gate ignored")
	}
	if err := l.Migrate(1); err != nil {
		t.Fatal(err)
	}
	if err := l.Migrate(1); err != nil {
		t.Fatal("migration not idempotent")
	}
	if err := l.Migrate(3); err == nil {
		t.Fatal("migration skipped")
	}
	for _, tc := range []struct {
		from, to string
		n        int64
	}{{"a", "b", 101}, {"a", "b", 0}, {"a", "a", 1}, {"missing", "b", 1}} {
		if err := Transfer(l, tc.from, tc.to, tc.n); err == nil {
			t.Fatal("invalid transfer accepted")
		}
		if l.Balance("a") != 100 || l.Balance("b") != 0 {
			t.Fatal("partial write")
		}
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Transfer(l, "a", "b", 5); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if l.Balance("a") != 50 || l.Balance("b") != 50 {
		t.Fatal("lost update")
	}
	overflow := NewLedger(map[string]int64{"a": 2, "b": math.MaxInt64})
	_ = overflow.Migrate(1)
	if err := Transfer(overflow, "a", "b", 1); err == nil || overflow.Balance("a") != 2 {
		t.Fatal("overflow rollback")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
