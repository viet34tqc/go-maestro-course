# Session 034 — Lời giải: Concurrency và cancellation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Map(ctx context.Context,limit int,in []int,fn func(context.Context,int)(int,error))([]int,error)
```

Trước khi tạo worker, từ chối limit nhỏ hơn 1, fn nil hoặc context đã lỗi. Tạo out có cùng độ dài input và channel jobs để gửi chỉ số. Chỉ tạo tối đa limit worker, hoặc ít hơn nếu input ngắn hơn limit.

Mỗi worker nhận chỉ số, gọi fn với context và giá trị tương ứng, rồi ghi kết quả vào đúng vị trí. Nếu callback lỗi, giữ lỗi đầu tiên dưới mutex để tránh các worker ghi đè đồng thời. Sau khi gửi việc, đóng jobs và Wait cho tất cả worker xong. Cuối cùng, ưu tiên trả lỗi context nếu đã hủy, rồi lỗi callback nếu có; chỉ trả out khi toàn bộ lần gọi thành công.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b06
```

## Đáp án bài tập 2

Limit 4 là giới hạn của một lần Map, không phải giới hạn chung của service. Với 100 request cùng chạy, tổng số callback có thể vượt xa pool 20 kết nối. Muốn bảo vệ tài nguyên chung cần một giới hạn dùng chung hoặc cơ chế chờ của pool kèm timeout phù hợp.

Bài này quy định nếu có lỗi thì trả nil result, kể cả một số mục đã xong. Nếu muốn trả kết quả từng phần, API phải nói rõ mục nào thành công và mục nào lỗi; không nên tự đổi quy tắc trong lúc triển khai Map.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
[9 1]
```

Mỗi goroutine ghi vào chỉ số riêng, và main chỉ in sau Wait. Thứ tự hoàn thành vì vậy không đổi vị trí hai kết quả 9 và 1.

## Đáp án tìm và sửa lỗi

Hàm trả out khi goroutine vẫn có thể ghi out[0], nên người gọi nhận một slice chưa hoàn tất và có nguy cơ race. Cần chờ worker kết thúc trước return, đồng thời tổ chức giới hạn số worker và lỗi theo yêu cầu Map. Test điều khiển thời điểm callback hoàn tất bằng channel rồi xác nhận hàm không trả sớm.

Bạn có thể đối chiếu [bài học](../034/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session034

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
