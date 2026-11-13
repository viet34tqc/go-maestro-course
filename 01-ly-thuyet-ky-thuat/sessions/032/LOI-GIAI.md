# Session 032 — Lời giải: Goroutines, channels và select

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Squares(ctx context.Context, input []int, workers int) ([]int, error)
```

Kiểm tra workers dương trước khi bắt đầu. Producer gửi từng công việc kèm chỉ số đầu vào rồi đóng jobs khi hoàn tất; mỗi worker nhận việc, bình phương và gửi cặp chỉ số/kết quả. Bên thu dùng chỉ số để ghi vào đúng phần tử của slice, nên thứ tự worker hoàn thành không làm đổi thứ tự kết quả.

Mọi thao tác có thể chờ trên channel cần có nhánh theo dõi context để thoát khi hủy. Bên điều phối chờ worker xong rồi đóng results; trước khi trả về, hàm còn phải chờ producer kết thúc. Việc worker đã dừng chưa chứng minh producer không còn đọc input. Chỉ sau khi toàn bộ pipeline dừng, bên gọi mới có thể dùng lại input mà không tranh chấp bộ nhớ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b15
```

## Đáp án bài tập 2

Nếu từng worker tự đóng results, worker đầu tiên xong có thể đóng khi worker khác còn gửi. Lần gửi sau sẽ panic, hoặc hai lần đóng sẽ gây panic đóng channel đã đóng. Chỉ một bên điều phối nên đóng results sau khi Wait xác nhận mọi worker đã kết thúc.

Buffer chỉ làm thay đổi lúc gửi bị chặn, không thay quyền đóng channel hay thay việc chờ goroutine dừng. Khi hủy, cần chờ cả producer. Test có thể dùng channel để bảo đảm pipeline đang chạy rồi mới hủy; sau khi hàm trả, sửa input và chạy dưới -race để phát hiện producer còn đọc nó.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `[4 0 9] <nil>`.

Squares giữ thứ tự input nên ba bình phương là 4, 0 và 9. Số worker lớn hơn số phần tử không được làm đổi thứ tự hoặc tạo thêm kết quả.

## Đáp án tìm và sửa lỗi

Không để mỗi worker gọi close(results). Chuyển việc đóng sang một bên điều phối, sau khi Wait xác nhận mọi worker không còn gửi nữa. Khi hủy, chờ thêm producer trước return; test dùng channel điều khiển lúc pipeline đang chạy rồi hủy, sau đó sửa input dưới -race để phát hiện người đọc còn sót.

Bạn có thể đối chiếu [bài học](../032/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session032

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
