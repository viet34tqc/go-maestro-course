# Session 045 — Write idempotency, concurrency và outbox

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md); [Session 033](../033/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Apply` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Client có thể gửi lại cùng yêu cầu khi chưa nhận được phản hồi, dù server đã ghi dữ liệu thành công. Idempotency là cách để lần gửi lại ấy trả kết quả đã có mà không tạo thêm thay đổi. Key chống trùng cần gắn với tenant để yêu cầu của hai khách hàng không bị coi là một.

Ví dụ đầu chỉ lưu kết quả theo key trong map để làm rõ ý tưởng. Lab sẽ bổ sung kiểm tra nội dung, phiên bản và đồng bộ; lưu trong bộ nhớ vẫn chưa có tính bền vững khi tiến trình dừng.

## 3. Mental model

Một request retry có thể đại diện cho cùng một ý định ghi. Idempotency record giúp nhận lại ý định ấy; transaction phải giữ kết quả, thay đổi dữ liệu và outbox nhất quán theo contract đã chọn.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	seen := map[string]int{}
	version := 0
	apply := func(key string) int {
		if old, ok := seen[key]; ok {
			return old
		}
		version++
		seen[key] = version
		return version
	}
	fmt.Println(apply("a:key1"), apply("a:key1"))
	fmt.Println(version)
}

// Output:
// 1 1
// 1
```

Hàm apply kiểm tra seen trước khi tăng version. Lần đầu với a:key1 chưa có kết quả nên version tăng thành 1 và được lưu lại. Lần thứ hai tìm thấy kết quả cũ, trả 1 ngay và không tăng version, vì vậy cả hai kết quả cùng là 1 và version cuối vẫn bằng 1.

Thứ tự tra key cũ trước khi kiểm tra trạng thái hiện tại rất quan trọng. Trong lab, dữ liệu có thể đã được cập nhật tiếp sau lần ghi đầu; một replay hợp lệ vẫn phải nhận Result gốc của nó. Nếu kiểm tra expected version trước, replay có thể bị báo xung đột sai chỉ vì đã có yêu cầu khác ghi sau đó.

Optimistic version là cách chỉ chấp nhận ghi khi phiên bản hiện tại khớp phiên bản Expected mà yêu cầu gửi kèm.

Ví dụ thứ hai: Cùng key mà Payload hoặc Expected khác là xung đột, không phải replay hợp lệ. Outbox là nơi ghi sự kiện cùng giao dịch với state; publisher gửi sự kiện tới broker và consumer nhận để xử lý. Nếu publisher phải gửi lại sau sự cố, consumer vẫn cần chống trùng, còn dữ liệu chống trùng phải được giữ đủ lâu cho khoảng thời gian client có thể retry.

## 5. Why & Trade-offs

Mutex làm các bước trong Store không xen vào nhau giữa goroutine, nhưng không giữ dữ liệu khi tiến trình dừng và không bảo vệ nhiều bản sao service. Muốn chống trùng bền vững cần DB transaction, ràng buộc duy nhất và outbox phù hợp. Publisher có thể gửi lại sau sự cố, nên consumer vẫn phải tránh xử lý trùng sự kiện.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://www.postgresql.org/docs/current/transaction-iso.html)
- [Tài liệu chính thức 2](https://www.postgresql.org/docs/current/sql-insert.html)
- [Tài liệu chính thức 3](https://go.dev/doc/database/execute-transactions)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func (s *Store) Apply(w Write) (Result, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Store là mô hình trong bộ nhớ, không phải nơi lưu bền. Key chống trùng gồm tenant và key; fingerprint phải phản ánh cả Expected lẫn Payload.
- Nếu cùng key có nội dung trùng khớp, trả Result gốc ngay cả khi state đã có phiên bản mới hơn. Cùng key nhưng nội dung khác phải trả ErrConflict.
- Với key mới, Expected phải khớp version hiện tại. Một mutex phải giữ chung phần tra chống trùng, cập nhật state và append event để replay đồng thời không tạo thêm event.
- Events phải trả bản sao dữ liệu. Muốn bảo đảm qua sự cố tiến trình cần PostgreSQL transaction/outbox ở phần tích hợp, không chỉ mutex và map.


#### Bài tập 2 — Giải thích

DB commit thành công nhưng tiến trình dừng trước khi gửi event tới broker thì chuyện gì xảy ra? Nếu publisher gửi xong rồi dừng trước khi đánh dấu đã gửi, điều gì có thể lặp lại?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../045/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
var s Store
_, _ = s.Apply(Write{"a","one","on",0})
_, err := s.Apply(Write{"a","two","off",0})
fmt.Println(errors.Is(err, ErrConflict), len(s.Events()))
```

#### Tìm và sửa lỗi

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

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
func (s *Store) Apply(w Write) (Result, error)
```

Apply kiểm tra tenant, key và Expected rồi tính fingerprint, tức dấu nhận dạng từ Expected cùng Payload. Giữ một mutex cho toàn bộ phần kiểm tra và cập nhật. Trước hết tra cặp tenant/key trong seen: nếu đã có cùng fingerprint, trả Result đã lưu ngay; nếu fingerprint khác, trả ErrConflict.

Chỉ với key mới, đọc state hiện tại của tenant và so Version với Expected. Nếu khớp, tạo Result có version tăng một, cập nhật state, lưu kết quả chống trùng rồi append event trước khi nhả khóa. Cách này làm nhiều replay đồng thời chỉ tạo một event. Events phải trả bản sao slice để người gọi không sửa được outbox bên trong Store. Toàn bộ bảo đảm ở đây chỉ nằm trong một tiến trình; muốn giữ qua sự cố phải dùng DB transaction và outbox thật.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b25
```

### Đáp án bài tập 2

Nếu commit dữ liệu rồi mới gửi event tới broker, tiến trình có thể chết giữa hai bước. Dữ liệu đã được ghi nhưng event chưa được gửi và không còn gì để nhắc phải gửi lại. Durable outbox giải quyết bằng cách ghi dữ liệu cùng bản ghi sự kiện trong một DB transaction, rồi để publisher đọc outbox và gửi sau.

Publisher vẫn có thể gửi thành công rồi chết trước khi đánh dấu đã gửi. Lần chạy tiếp theo sẽ gửi lại event đó, nên consumer cần chống xử lý trùng theo ID sự kiện. Mutex và map trong lab không cung cấp tính bền vững này; chúng chỉ mô phỏng việc state, kết quả chống trùng và event được đổi cùng nhau trong bộ nhớ.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true 1`.

Lần đầu tăng version của tenant a lên 1 và tạo một event. Lần thứ hai dùng key mới nhưng Expected vẫn là 0 nên xung đột; không có event thứ hai được thêm.

### Đáp án tìm và sửa lỗi

Đổi cách ghép hai thao tác: ghi state và bản ghi outbox trong cùng transaction, thay vì commit rồi mới gọi broker.Publish như fragment. Test lỗi sau bước ghi đầu phải cho thấy cả state lẫn event đều chưa được commit. Với publisher, mô phỏng gửi xong nhưng chưa đánh dấu để kiểm tra consumer vẫn chống xử lý trùng.

Bạn có thể đối chiếu [bài học](../045/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session045

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
