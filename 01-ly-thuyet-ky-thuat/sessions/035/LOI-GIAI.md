# Session 035 — Lời giải: Resource ownership và graceful shutdown

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Stop(ctx context.Context,drain func(context.Context)error,cleanup func()error)(err error)
```

Dùng biến trả về err có tên để defer có thể bổ sung lỗi cleanup trước khi hàm trả hẳn. Đặt defer gọi cleanup ở đầu, rồi gộp lỗi cleanup với err bằng errors.Join. Như vậy mọi đường return đều đóng đúng một lần và errors.Is vẫn tìm được từng nguyên nhân.

Trước khi drain, kiểm tra ctx.Err để bỏ qua bước chờ khi ngân sách đã hết. Nếu context còn dùng được, gọi drain bằng chính ctx đó. Sau khi drain trả về, kiểm tra ctx.Err lần nữa và gộp thêm lỗi context khi cần; callback trả nil không thể biến một lần shutdown đã quá hạn thành thành công.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b05
```

## Đáp án bài tập 2

Chạy drain trong goroutine rồi return khi timer hết không khiến goroutine tự dừng. Nó có thể vẫn sử dụng tài nguyên mà cleanup vừa đóng, nên cách này dễ tạo lỗi vòng đời hoặc bỏ lại công việc nền.

Hãy yêu cầu drain hợp tác với context và chờ nó hoàn tất trước khi đóng tài nguyên. Shutdown nên có ngân sách riêng, vì request context thường đã hủy. Cleanup không nhận context trong chữ ký này, nên bản thân nó phải có cách kết thúc trong thời gian hữu hạn.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
closed
<nil>
```

defer chạy closeResource trước khi stop trả hẳn về main, nên closed xuất hiện trước dòng in lỗi nil.

## Đáp án tìm và sửa lỗi

Nếu drain lỗi, return chạy trước cleanup nên tài nguyên bị bỏ quên. Đưa cleanup vào defer và gộp lỗi bằng errors.Join thay vì chỉ chạy ở cuối nhánh thành công. Test cho cả hai callback lỗi, kiểm tra cleanup gọi đúng một lần và errors.Is nhận ra cả hai lỗi.

Bạn có thể đối chiếu [bài học](../035/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session035

go 1.25.0
```

### `main.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	defer func() { err = errors.Join(err, cleanup()) }()
	if err = ctx.Err(); err != nil {
		return err
	}
	err = drain(ctx)
	if ctx.Err() != nil {
		err = errors.Join(err, ctx.Err())
	}
	return err
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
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
	"testing"
	"time"
)

func TestStop(t *testing.T) {
	cleanupErr := errors.New("close failed")
	closed := 0
	drained := false
	err := Stop(context.Background(), func(context.Context) error { drained = true; return nil }, func() error { closed++; return cleanupErr })
	if !drained || closed != 1 || !errors.Is(err, cleanupErr) {
		t.Fatalf("cleanup %v %d %v", drained, closed, err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	err = Stop(ctx, func(context.Context) error { t.Fatal("drain called after deadline"); return nil }, func() error { closed++; return nil })
	if !errors.Is(err, context.DeadlineExceeded) || closed != 2 {
		t.Fatalf("deadline %v close=%d", err, closed)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	entered := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- Stop(ctx2, func(c context.Context) error { close(entered); <-c.Done(); return c.Err() }, func() error { return nil })
	}()
	<-entered
	cancel2()
	if !errors.Is(<-done, context.Canceled) {
		t.Fatal("cancellation lost")
	}
}

func TestStopJoinsCauses(t *testing.T) {
	drainErr := errors.New("drain failed")
	cleanupErr := errors.New("cleanup failed")
	err := Stop(context.Background(), func(context.Context) error { return drainErr }, func() error { return cleanupErr })
	if !errors.Is(err, drainErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("lost causes: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = Stop(ctx, func(context.Context) error { cancel(); return nil }, func() error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("callback concealed cancellation: %v", err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
