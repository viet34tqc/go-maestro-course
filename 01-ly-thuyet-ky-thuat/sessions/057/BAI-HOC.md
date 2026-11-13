# Session 057 — Bounded fan-out và partial success

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết FanOut để gọi nhiều job với số worker hữu hạn mà vẫn giữ thứ tự kết quả. Bạn cần phân biệt provider trả rỗng thành công với provider chưa trả lời được, rồi giải thích API nên thể hiện phần dữ liệu còn thiếu ra sao.

## 2. Fundamental concepts

Một endpoint tổng hợp có thể cần gọi AO, CloudCheck và một provider khác trước khi trả response. Fan-out là cách tách công việc thành nhiều lời gọi như vậy. Nếu tạo một goroutine cho mọi phần tử mà không giới hạn, một request lớn có thể làm cạn connection pool và đẩy tải sang upstream. Giới hạn worker giúp kiểm soát số cuộc gọi đang chạy, nhưng tổng tải từ nhiều request và số việc đang đợi cũng phải có giới hạn riêng.

Khi các provider trả kết quả khác nhau, API cần nói rõ có cho phép kết quả một phần hay không. Ví dụ A trả một thiết bị, B timeout, C trả danh sách rỗng: C đã trả lời thành công rằng không có dữ liệu, còn B chưa cho biết có dữ liệu hay không. Nếu API cho partial success, response giữ dữ liệu A và lỗi B theo từng provider thay vì đổi timeout thành danh sách rỗng. Nếu API cần đủ dữ liệu để tránh hiểu sai, nó có thể từ chối toàn bộ theo quy tắc đã thống nhất.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Fan-out chia request thành nhiều nhánh; mỗi nhánh tiêu tốn thời gian và capacity. Trước khi chạy, hãy quyết định dữ liệu nào bắt buộc, dữ liệu nào được thiếu và cách nói rõ phần thiếu với caller.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	type result struct {
		provider string
		count    int
		failed   bool
	}
	results := []result{{"a", 1, false}, {"b", 0, true}, {"c", 0, false}}
	for _, r := range results {
		if r.failed {
			fmt.Println(r.provider, "timeout")
			continue
		}
		fmt.Println(r.provider, r.count)
	}
}

// Output:
// a 1
// b timeout
// c 0
```

Ba dòng output giữ được sự khác nhau giữa có một bản ghi, timeout và có không bản ghi. Hàm trong lab còn giữ đúng thứ tự job đầu vào, dù chúng hoàn tất khác thứ tự; mỗi worker ghi vào vị trí của riêng mình rồi caller chờ tất cả xong. Context được truyền vào job không tự giết goroutine đang treo. Adapter phải dùng timeout và truyền context tới HTTP hoặc database API có hỗ trợ hủy để việc giới hạn worker không trở thành chờ vô hạn.

## 5. Why & Trade-offs

Fan-out phù hợp khi một response thật sự cần dữ liệu của nhiều provider. Trước khi cho trả kết quả một phần, người thiết kế cần biết người dùng có hiểu response chưa đầy đủ hay sẽ ra quyết định sai từ phần thiếu. Đồng thời, giới hạn worker cần đi cùng giới hạn hàng chờ và timeout, vì một cuộc gọi treo vẫn giữ tài nguyên dù số goroutine đã được khống chế.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/pipelines).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. FanOut cần giữ thứ tự input và giữ lỗi riêng của từng job ngay cả khi job khác thành công. Limit bằng 0 phải báo lỗi, context đã hủy không được khởi chạy job, và số job thực sự chạy cùng lúc không được vượt limit.
2. **Giải thích:** Ba provider trả success, timeout và empty success. Response nên biểu diễn thế nào? Vì sao empty success khác timeout? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Job func(context.Context) (string, error)
type Result struct {
	Value string
	Err   error
}

func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error) {
	panic("exercise not implemented")
}

func main() {
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "ok", nil }}, 2)
	fmt.Println(r[0].Value, err)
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

Hàm cần viết: `func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error) {
	if limit < 1 {
		return nil, errors.New("positive limit required")
	}
	out := make([]Result, len(jobs))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range min(limit, len(jobs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				if err := ctx.Err(); err != nil {
					out[i].Err = err
					continue
				}
				out[i].Value, out[i].Err = jobs[i](ctx)
			}
		}()
	}
	for i := range jobs {
		indices <- i
	}
	close(indices)
	wg.Wait()
	return out, nil
}
```

FanOut tạo trước vị trí kết quả cho từng input để việc hoàn tất nhanh hay chậm không đổi thứ tự response. Những worker được giới hạn nhận index riêng rồi ghi Result và lỗi của job vào đúng vị trí đó. Caller chỉ nhận slice sau khi worker kết thúc, nên không đọc cùng lúc dữ liệu còn đang ghi. Limit không hợp lệ hoặc context đã hủy được xử lý trước khi bắt đầu job để không tạo việc ngoài điều kiện cho phép.


### Đáp án bài tập 2

**Tình huống:** Ba provider trả success, timeout và empty success. Response nên biểu diễn thế nào? Vì sao empty success khác timeout?

Nếu API cho phép trả kết quả một phần, response nên giữ dữ liệu provider thành công và kèm lỗi timeout của provider chưa trả lời. Provider trả danh sách rỗng vẫn là thành công vì nó đã hoàn tất việc tìm và báo không có bản ghi. Timeout lại nghĩa là chưa biết provider có dữ liệu hay không, nên không được biểu diễn giống một danh sách rỗng đầy đủ.

Nếu một màn hình chỉ có ý nghĩa khi đủ mọi provider, endpoint có thể chọn fail toàn bộ theo quy tắc đã công bố. Test cần tạo đủ ba loại kết quả, kiểm tra dữ liệu thành công không bị xóa và lỗi còn gắn đúng provider. Dù lựa chọn trả một phần hay tất cả, giới hạn số cuộc gọi và deadline vẫn cần được giữ để một provider chậm không chiếm worker mãi.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session057

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Job func(context.Context) (string, error)
type Result struct {
	Value string
	Err   error
}

func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error) {
	if limit < 1 {
		return nil, errors.New("positive limit required")
	}
	out := make([]Result, len(jobs))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range min(limit, len(jobs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				if err := ctx.Err(); err != nil {
					out[i].Err = err
					continue
				}
				out[i].Value, out[i].Err = jobs[i](ctx)
			}
		}()
	}
	for i := range jobs {
		indices <- i
	}
	close(indices)
	wg.Wait()
	return out, nil
}

func main() {
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "ok", nil }}, 2)
	fmt.Println(r[0].Value, err)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import "testing"
import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

func TestContracts(t *testing.T) {
	boom := errors.New("provider down")
	r, err := FanOut(context.Background(), []Job{func(context.Context) (string, error) { return "a", nil }, func(context.Context) (string, error) { return "", boom }}, 1)
	if err != nil || len(r) != 2 || r[0].Value != "a" || !errors.Is(r[1].Err, boom) {
		t.Fatalf("%v %v", r, err)
	}
	if _, err = FanOut(context.Background(), nil, 0); err == nil {
		t.Fatal("invalid limit accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, err = FanOut(ctx, []Job{func(context.Context) (string, error) { t.Error("cancelled job invoked"); return "", nil }}, 2)
	if err != nil || !errors.Is(r[0].Err, context.Canceled) {
		t.Fatal(r, err)
	}
	var mu sync.Mutex
	active, peak := 0, 0
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	jobs := make([]Job, 4)
	for i := range jobs {
		jobs[i] = func(context.Context) (string, error) {
			mu.Lock()
			active++
			peak = max(peak, active)
			mu.Unlock()
			entered <- struct{}{}
			<-release
			mu.Lock()
			active--
			mu.Unlock()
			return "ok", nil
		}
	}
	done := make(chan struct{})
	go func() { defer close(done); _, _ = FanOut(context.Background(), jobs, 2) }()
	<-entered
	<-entered
	close(release)
	<-done
	if peak != 2 {
		t.Fatalf("peak concurrency=%d", peak)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
