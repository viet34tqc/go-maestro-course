# Session 032 — Goroutines, channels và select

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Squares` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi chia việc cho nhiều goroutine, cần biết ai gửi công việc, ai nhận và ai chịu trách nhiệm báo đã hết dữ liệu. Channel là đường truyền dữ liệu giữa các goroutine; producer là bên tạo và gửi việc, còn worker là bên nhận và xử lý. Nếu đóng channel khi vẫn còn người gửi, chương trình có thể panic.

Ví dụ đầu chỉ có một worker để thấy rõ vòng đời của jobs. Main gửi một số, đóng channel rồi chờ worker kết thúc.

## 3. Mental model

Channel là điểm trao đổi hoặc phối hợp giữa goroutines. Hãy xác định ai gửi, ai nhận, ai đóng và điều gì giúp mỗi bên thoát; một phía bỏ cuộc có thể khiến phía kia chờ mãi.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := range jobs {
			fmt.Println(n * n)
		}
	}()
	jobs <- 3
	close(jobs)
	wg.Wait()
}

// Output:
// 9
```

Trước khi tạo goroutine, wg.Add(1) ghi nhận có một công việc cần chờ. Worker dùng range jobs để nhận từng số và in bình phương; khi main đóng jobs, vòng range kết thúc và defer wg.Done báo công việc đã xong. Vì main gọi wg.Wait trước khi thoát, dòng 9 được in xong trước lúc chương trình kết thúc.

Trong pipeline có nhiều worker, nguyên tắc vẫn là bên biết chắc không còn lần gửi nào mới được đóng channel. Producer có thể đóng jobs khi đã gửi hết. Với results do nhiều worker cùng gửi, cần một bên điều phối chờ tất cả worker rồi mới đóng.

Ví dụ thứ hai: Với hai worker cùng gửi results, không để worker đầu tiên hoàn tất tự đóng channel. Bên điều phối cần chờ cả hai rồi mới đóng, để worker còn lại vẫn gửi được kết quả. Muốn giữ thứ tự đầu vào thì gửi kèm chỉ số thay vì dựa vào thứ tự dữ liệu đến.

## 5. Why & Trade-offs

Worker pool hữu ích khi cần xử lý nhiều mục mà vẫn kiểm soát số goroutine. Hãy xác định rõ ai đóng từng channel và ai chờ toàn bộ pipeline dừng. Tăng buffer chỉ thay mức độ bị chặn, không sửa được việc đóng channel quá sớm hoặc producer còn đọc input sau khi hàm đã trả.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/blog/pipelines)
- [Tài liệu chính thức 2](https://pkg.go.dev/sync)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Squares(ctx context.Context, input []int, workers int) ([]int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Workers phải dương. Mỗi phần tử input được bình phương đúng một lần và kết quả phải giữ thứ tự đầu vào, dù các worker xong khác thứ tự. Input rỗng trả slice rỗng.
- Nếu context bị hủy, trả lỗi context và bảo đảm mọi lần gửi/nhận trên channel có đường thoát.
- Producer đóng jobs khi gửi xong; bên điều phối chờ tất cả worker rồi mới đóng results. Hàm chỉ được trả sau khi cả producer lẫn worker đã kết thúc.


#### Bài tập 2 — Giải thích

Vì sao không để mỗi worker đóng channel results? Thêm buffer có sửa được lỗi đó không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../032/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
out, err := Squares(context.Background(), []int{-2, 0, 3}, 8)
fmt.Println(out, err)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for i := 0; i < workers; i++ {
	go func() {
		defer close(results)
		for job := range jobs {
			results <- job.value * job.value
		}
	}()
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Squares(ctx context.Context, input []int, workers int) ([]int, error) {
	panic("exercise not implemented")
}

func main() {
	values, err := Squares(context.Background(), []int{3, 1, 2}, 2)
	fmt.Println(values, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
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
func Squares(ctx context.Context, input []int, workers int) ([]int, error)
```

Kiểm tra workers dương trước khi bắt đầu. Producer gửi từng công việc kèm chỉ số đầu vào rồi đóng jobs khi hoàn tất; mỗi worker nhận việc, bình phương và gửi cặp chỉ số/kết quả. Bên thu dùng chỉ số để ghi vào đúng phần tử của slice, nên thứ tự worker hoàn thành không làm đổi thứ tự kết quả.

Mọi thao tác có thể chờ trên channel cần có nhánh theo dõi context để thoát khi hủy. Bên điều phối chờ worker xong rồi đóng results; trước khi trả về, hàm còn phải chờ producer kết thúc. Việc worker đã dừng chưa chứng minh producer không còn đọc input. Chỉ sau khi toàn bộ pipeline dừng, bên gọi mới có thể dùng lại input mà không tranh chấp bộ nhớ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b15
```

### Đáp án bài tập 2

Nếu từng worker tự đóng results, worker đầu tiên xong có thể đóng khi worker khác còn gửi. Lần gửi sau sẽ panic, hoặc hai lần đóng sẽ gây panic đóng channel đã đóng. Chỉ một bên điều phối nên đóng results sau khi Wait xác nhận mọi worker đã kết thúc.

Buffer chỉ làm thay đổi lúc gửi bị chặn, không thay quyền đóng channel hay thay việc chờ goroutine dừng. Khi hủy, cần chờ cả producer. Test có thể dùng channel để bảo đảm pipeline đang chạy rồi mới hủy; sau khi hàm trả, sửa input và chạy dưới -race để phát hiện producer còn đọc nó.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `[4 0 9] <nil>`.

Squares giữ thứ tự input nên ba bình phương là 4, 0 và 9. Số worker lớn hơn số phần tử không được làm đổi thứ tự hoặc tạo thêm kết quả.

### Đáp án tìm và sửa lỗi

Không để mỗi worker gọi close(results). Chuyển việc đóng sang một bên điều phối, sau khi Wait xác nhận mọi worker không còn gửi nữa. Khi hủy, chờ thêm producer trước return; test dùng channel điều khiển lúc pipeline đang chạy rồi hủy, sau đó sửa input dưới -race để phát hiện người đọc còn sót.

Bạn có thể đối chiếu [bài học](../032/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session032

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Squares(ctx context.Context, input []int, workers int) ([]int, error) {
	if workers < 1 {
		return nil, errors.New("workers must be positive")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	type job struct{ index, value int }
	type result struct{ index, value int }
	jobs := make(chan job)
	results := make(chan result, workers)
	producerDone := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					select {
					case results <- result{j.index, j.value * j.value}:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	go func() {
		defer close(producerDone)
		defer close(jobs)
		for i, v := range input {
			select {
			case jobs <- job{i, v}:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); <-producerDone; close(results) }()
	out := make([]int, len(input))
	for r := range results {
		out[r.index] = r.value
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	values, err := Squares(context.Background(), []int{3, 1, 2}, 2)
	fmt.Println(values, err)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestSquares(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		got, err := Squares(context.Background(), []int{3, -2, 0, 7}, workers)
		if err != nil || !reflect.DeepEqual(got, []int{9, 4, 0, 49}) {
			t.Fatal(got, err)
		}
	}
	got, err := Squares(context.Background(), nil, 2)
	if err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := Squares(context.Background(), nil, 0); err == nil {
		t.Fatal("invalid worker count")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Squares(ctx, []int{1}, 2); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// Observe the first select, so cancellation occurs only after the pipeline is active.
type activeContext struct {
	context.Context
	active chan struct{}
	once   sync.Once
}

func (c *activeContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.active) })
	return c.Context.Done()
}
func TestActiveCancellationReturnsInputOwnership(t *testing.T) {
	for iteration := 0; iteration < 40; iteration++ {
		parent, cancel := context.WithCancel(context.Background())
		ctx := &activeContext{Context: parent, active: make(chan struct{})}
		input := make([]int, 50000)
		done := make(chan error, 1)
		go func() { _, err := Squares(ctx, input, 2); done <- err }()
		select {
		case <-ctx.active:
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("pipeline never became active")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("pipeline did not join")
		}
		// Caller owns the backing array again after return, including on cancellation.
		// Under -race this catches a producer still reading input after workers stopped.
		for i := range input {
			input[i] = iteration
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
