# Session 034 — Concurrency và cancellation

**Nhóm:** Backend thường dùng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Map` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một request có thể phải tra nhiều mục độc lập, nên chạy đồng thời sẽ giảm thời gian chờ. Nhưng nếu mỗi mục tạo một goroutine và gọi DB ngay, đầu vào lớn có thể dùng quá nhiều kết nối. Worker pool là nhóm goroutine cố định cùng nhận công việc, giúp đặt giới hạn rõ ràng.

Ví dụ đầu chưa giới hạn số goroutine; nó chỉ minh họa cách giữ thứ tự kết quả. Mỗi goroutine được giao chỉ số riêng để biết mình phải ghi vào vị trí nào.

## 3. Mental model

Concurrency làm nhiều việc tiến triển cùng lúc nhưng không tạo ra capacity vô hạn. Hãy đếm số việc đang chạy và đang chờ; giới hạn chỉ có ích khi mọi đường khởi chạy đều đi qua nó.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	input := []int{3, 1}
	out := make([]int, len(input))
	var wg sync.WaitGroup
	for i, value := range input {
		wg.Add(1)
		go func(i, value int) {
			defer wg.Done()
			out[i] = value * value
		}(i, value)
	}
	wg.Wait()
	fmt.Println(out)
}

// Output:
// [9 1]
```

Vòng lặp truyền cả i và value vào goroutine, rồi goroutine bình phương value và ghi vào out[i]. Dù phép tính với 1 có thể xong trước phép tính với 3, hai kết quả vẫn nằm đúng vị trí tương ứng. wg.Wait chờ mọi goroutine hoàn tất trước khi main đọc out, nên chương trình luôn in [9 1].

Các goroutine ở đây ghi vào phần tử khác nhau. Nếu chúng cùng append vào một slice hoặc cùng ghi một biến lỗi, bạn cần đồng bộ riêng. Trong lab, lỗi đầu tiên được bảo vệ bằng mutex còn kết quả được ghi theo chỉ số.

Callback là hàm fn được truyền vào Map để xử lý từng giá trị.

Ví dụ thứ hai: Map có limit 4 chỉ giới hạn bốn callback trong chính lần gọi ấy. Khi 100 request cùng gọi Map, tổng số callback có thể tới 400. Vì thế giới hạn từng request và giới hạn tài nguyên dùng chung là hai bài toán cần xem riêng.

## 5. Why & Trade-offs

Dùng worker pool khi đầu vào có nhiều việc độc lập nhưng số tài nguyên đồng thời cần được giới hạn. Giới hạn của Map chỉ có phạm vi một lần gọi, nên không thay giới hạn dùng chung cho cả service. Mã lab có thể tiếp tục xử lý các mục khác sau khi ghi nhận lỗi callback; khi trả về vẫn chờ tất cả worker và trả nil result nếu có lỗi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/blog/pipelines)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Từ chối limit nhỏ hơn 1 hoặc fn nil. Nếu context đã hủy trước khi bắt đầu thì không gọi callback.
- Trong mỗi lần Map, số callback chạy đồng thời không vượt limit. Kết quả thành công phải giữ thứ tự input, bất kể thứ tự hoàn thành.
- Khi callback lỗi hoặc context bị hủy, trả nil result cùng lỗi mà bên gọi còn nhận ra nguyên nhân. Trước khi trả về ở mọi nhánh, phải chờ toàn bộ worker kết thúc.


#### Bài tập 2 — Giải thích

Limit 4 trong Map có bảo vệ pool DB 20 kết nối khi có 100 request không? Có nên trả kết quả đã làm được khi một callback (hàm được truyền vào) lỗi?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../034/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
go func() { out[0] = fn(input[0]) }()
return out, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"fmt"
)

// Limit is per Map invocation, not global across requests. fn must honor ctx.
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	panic("exercise not implemented")
}
func main() {
	v, err := Map(context.Background(), 2, []int{3, 1}, func(_ context.Context, n int) (int, error) { return n * n, nil })
	fmt.Println(v, err)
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
func Map(ctx context.Context,limit int,in []int,fn func(context.Context,int)(int,error))([]int,error)
```

Trước khi tạo worker, từ chối limit nhỏ hơn 1, fn nil hoặc context đã lỗi. Tạo out có cùng độ dài input và channel jobs để gửi chỉ số. Chỉ tạo tối đa limit worker, hoặc ít hơn nếu input ngắn hơn limit.

Mỗi worker nhận chỉ số, gọi fn với context và giá trị tương ứng, rồi ghi kết quả vào đúng vị trí. Nếu callback lỗi, giữ lỗi đầu tiên dưới mutex để tránh các worker ghi đè đồng thời. Sau khi gửi việc, đóng jobs và Wait cho tất cả worker xong. Cuối cùng, ưu tiên trả lỗi context nếu đã hủy, rồi lỗi callback nếu có; chỉ trả out khi toàn bộ lần gọi thành công.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b06
```

### Đáp án bài tập 2

Limit 4 là giới hạn của một lần Map, không phải giới hạn chung của service. Với 100 request cùng chạy, tổng số callback có thể vượt xa pool 20 kết nối. Muốn bảo vệ tài nguyên chung cần một giới hạn dùng chung hoặc cơ chế chờ của pool kèm timeout phù hợp.

Bài này quy định nếu có lỗi thì trả nil result, kể cả một số mục đã xong. Nếu muốn trả kết quả từng phần, API phải nói rõ mục nào thành công và mục nào lỗi; không nên tự đổi quy tắc trong lúc triển khai Map.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
[9 1]
```

Mỗi goroutine ghi vào chỉ số riêng, và main chỉ in sau Wait. Thứ tự hoàn thành vì vậy không đổi vị trí hai kết quả 9 và 1.

### Đáp án tìm và sửa lỗi

Hàm trả out khi goroutine vẫn có thể ghi out[0], nên người gọi nhận một slice chưa hoàn tất và có nguy cơ race. Cần chờ worker kết thúc trước return, đồng thời tổ chức giới hạn số worker và lỗi theo yêu cầu Map. Test điều khiển thời điểm callback hoàn tất bằng channel rồi xác nhận hàm không trả sớm.

Bạn có thể đối chiếu [bài học](../034/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session034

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

// Limit is per Map invocation, not global across requests. fn must honor ctx.
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	if limit < 1 || fn == nil {
		return nil, errors.New("invalid limit or callback")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]int, len(in))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	for n := 0; n < limit && n < len(in); n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				v, err := fn(ctx, in[i])
				if err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					continue
				}
				out[i] = v
			}
		}()
	}
send:
	for i := range in {
		select {
		case <-ctx.Done():
			break send
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if first != nil {
		return nil, first
	}
	return out, nil
}
func main() {
	v, err := Map(context.Background(), 2, []int{3, 1}, func(_ context.Context, n int) (int, error) { return n * n, nil })
	fmt.Println(v, err)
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
	"sync/atomic"
	"testing"
)

func TestMap(t *testing.T) {
	if _, err := Map(context.Background(), 0, nil, func(context.Context, int) (int, error) { return 0, nil }); err == nil {
		t.Fatal("invalid limit accepted")
	}
	if _, err := Map(context.Background(), 1, nil, nil); err == nil {
		t.Fatal("nil callback accepted")
	}
	if out, err := Map(context.Background(), 1, nil, func(context.Context, int) (int, error) { t.Fatal("empty input invoked callback"); return 0, nil }); err != nil || len(out) != 0 {
		t.Fatalf("empty input: %v %v", out, err)
	}

	var active, peak atomic.Int32
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	var got []int
	var err error
	go func() {
		got, err = Map(context.Background(), 2, []int{3, 1, 2}, func(_ context.Context, n int) (int, error) {
			a := active.Add(1)
			for p := peak.Load(); a > p && !peak.CompareAndSwap(p, a); p = peak.Load() {
			}
			started <- struct{}{}
			<-release
			active.Add(-1)
			return n * n, nil
		})
		close(done)
	}()
	<-started
	<-started
	close(release)
	<-done
	if err != nil || !reflect.DeepEqual(got, []int{9, 1, 4}) || peak.Load() != 2 {
		t.Fatalf("%v %v peak=%d", got, err, peak.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Map(ctx, 1, []int{1}, func(context.Context, int) (int, error) { t.Fatal("called after cancel"); return 0, nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	sentinel := errors.New("provider")
	if _, err := Map(context.Background(), 1, []int{1}, func(context.Context, int) (int, error) { return 0, sentinel }); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
