# Session 042 — Database pools, migrations và transactions

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 040](../040/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Transfer` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Chuyển tiền cần trừ tài khoản này và cộng tài khoản kia như một công việc chung. Nếu chương trình chỉ thực hiện được một nửa, tổng tiền sẽ sai. Transaction là giao dịch bảo đảm các thay đổi cùng được ghi hoặc cùng bị hủy; connection pool là nhóm kết nối DB được dùng lại giữa nhiều yêu cầu.

Ví dụ đầu dùng hai biến trong bộ nhớ để thấy thứ tự kiểm tra trước khi thay đổi. Nó chưa mở PostgreSQL và cũng chưa thay cho transaction thực sự.

## 3. Mental model

Transaction gom nhiều thay đổi thành một đơn vị commit hoặc rollback. Connection pool giới hạn số đường tới DB; giữ transaction chờ quá lâu cũng là giữ một phần capacity của pool.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func transfer(a, b, amount int64) (int64, int64, bool) {
	if amount <= 0 || a < amount {
		return a, b, false
	}
	return a - amount, b + amount, true
}
func main() {
	a, b, ok := transfer(100, 0, 25)
	fmt.Println(a, b, ok)
	a, b, ok = transfer(a, b, 200)
	fmt.Println(a, b, ok)
}

// Output:
// 75 25 true
// 75 25 false
```

Hàm transfer từ chối số tiền không dương hoặc lớn hơn số dư a. Trong nhánh này, nó trả lại nguyên a và b cùng false, nên lời gọi chuyển 200 không làm mất số dư đã có. Khi đủ tiền, hàm trả a trừ amount và b cộng amount cùng true; sau lần chuyển 25, hai số dư trở thành 75 và 25.

Lab bổ sung những kiểm tra mà ví dụ ngắn chưa có: tài khoản phải tồn tại, hai tài khoản phải khác nhau và phép cộng không được vượt int64. Lab còn dùng mutex để nhiều goroutine không cùng đọc số dư cũ rồi ghi đè kết quả của nhau.

Ví dụ thứ hai: Migration là bước đổi schema, tức cấu trúc bảng, theo phiên bản, chẳng hạn đi từ 0 lên 1 rồi mới lên 2. Lab không cho nhảy từ 0 lên 2 và không thay đổi gì khi chạy lại cùng version. Trong Transfer, cùng một mutex bao trùm đọc, kiểm tra và ghi số dư, nên lần chuyển khác không thể chen vào giữa.

## 5. Why & Trade-offs

Ledger chỉ là mô hình trong bộ nhớ; mutex của nó không kiểm chứng transaction, pool hoặc migration trên PostgreSQL. Khi dùng DB thật, tránh giữ SQL transaction đang mở trong lúc chờ API từ xa, vì kết nối và khóa có thể bị giữ lâu. Nếu mất kết nối lúc Commit, kết quả có thể chưa rõ: không được coi timeout là bằng chứng chắc chắn chưa ghi rồi thử lại mù quáng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/database/execute-transactions)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Transfer(l *Ledger, from, to string, amount int64) error
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu l là nil hoặc schema chưa ở version 1, Transfer phải trả lỗi. Khi chuyển tiền, amount phải dương và from/to phải là hai tài khoản khác nhau có tồn tại.
- Không được chuyển nhiều hơn số dư nguồn hoặc cộng vượt int64 ở tài khoản đích. Nếu bất kỳ kiểm tra nào thất bại, cả hai số dư phải giữ nguyên.
- Khi hợp lệ, trừ nguồn và cộng đích trong cùng vùng khóa để các lần gọi đồng thời không làm mất cập nhật. Migrate phải đi theo thứ tự phiên bản; chạy lại cùng version không tạo thay đổi mới.


#### Bài tập 2 — Giải thích

Pool 100 kết nối có luôn nhanh hơn 10 không? Kiểm tra rollback và migration thật trên PostgreSQL thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../042/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
l.balances[from] -= amount
if l.balances[to] > maxInt64-amount {
	return errOverflow
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Transfer(l *Ledger,from,to string,amount int64)error
```

Transfer trước hết kiểm tra l khác nil, rồi khóa l.mu và đặt defer Unlock để toàn bộ lần chuyển dùng chung một vùng bảo vệ. Sau khi có khóa, yêu cầu schema đang ở version 1. Tiếp đó, hàm kiểm tra amount phải dương và from phải khác to. Hàm đọc số dư tài khoản nguồn vào a, số dư tài khoản đích vào b, đồng thời kiểm tra cả hai tài khoản đều tồn tại trong map.

Nếu thiếu tài khoản, a nhỏ hơn amount hoặc b lớn hơn maxInt64 trừ amount, trả lỗi ngay khi chưa sửa số dư nào. Chỉ khi tất cả kiểm tra đã qua mới ghi balances[from] = a - amount và balances[to] = b + amount. Vì khóa vẫn được giữ đến khi hàm trả về, lần chuyển khác không thể chen vào giữa bước đọc và ghi này. Migrate cũng cần khóa; nó cho phép giữ nguyên version hoặc tăng đúng một bước, còn nhảy bước hay quay lùi phải lỗi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b10
```

### Đáp án bài tập 2

Pool 100 kết nối không mặc nhiên nhanh hơn 10, vì DB có thể bị quá tải bởi nhiều truy vấn đồng thời. Hãy đo cả thời gian chờ lấy kết nối lẫn tải của DB để chọn giới hạn phù hợp.

Muốn kiểm tra rollback thật, dùng PostgreSQL: mở transaction, làm bước ghi đầu rồi cố ý khiến bước sau lỗi, rollback và đọc lại dữ liệu từ bên ngoài giao dịch. Kiểm tra migration bằng cách chạy đúng thứ tự, chạy lại cùng phiên bản và thử phiên bản không hợp lệ. Ledger chỉ là mô hình trong bộ nhớ; nó không kiểm chứng hành vi driver, khóa hoặc Commit của DB thật.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
75 25 true
75 25 false
```

Lần chuyển 25 đủ tiền nên hai số dư thành 75 và 25. Lần chuyển 200 bị từ chối và trả nguyên hai số dư ấy cùng false.

### Đáp án tìm và sửa lỗi

Dòng trừ số dư chạy trước kiểm tra overflow ở đích, nên nhánh lỗi vẫn làm mất tiền nguồn. Giữ cùng một khóa và kiểm tra mọi điều kiện trước khi sửa balances. Test phải lưu hai số dư ban đầu, gọi lần chuyển gây overflow rồi xác nhận cả hai số dư vẫn giữ nguyên.

Bạn có thể đối chiếu [bài học](../042/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session042

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
