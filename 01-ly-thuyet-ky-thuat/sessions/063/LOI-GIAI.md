# Session 063 — Lời giải: Caller và shared-work contexts

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	if err := caller.Err(); err != nil {
		return "", err
	}
	if budget <= 0 {
		return "", errors.New("positive shared budget required")
	}
	// Reads only: detach cancellation and bound the independent shared work.
	work, cancel := context.WithTimeout(context.WithoutCancel(caller), budget)
	result := make(chan fetchResult, 1)
	go func() { defer cancel(); v, err := fetch(work); result <- fetchResult{v, err} }()
	select {
	case <-caller.Done():
		return "", caller.Err()
	case r := <-result:
		return r.v, r.err
	case <-work.Done():
		// Completion also cancels work for cleanup. Prefer its buffered result
		// when completion and cancellation become ready together.
		select {
		case r := <-result:
			return r.v, r.err
		default:
			return "", work.Err()
		}
	}
}
```

SharedFetch kiểm tra caller trước khi khởi chạy, nên một request đã bị hủy không tạo thêm read không cần thiết; budget không dương cũng bị từ chối vì chưa có giới hạn thời gian hợp lệ.

Khi bắt đầu read, hàm tạo work context có deadline riêng thay vì thừa kế tín hiệu hủy của caller. Caller chờ bằng select nên có thể rời đi sớm, còn goroutine gửi kết quả vào channel có buffer mà không kẹt vì mất người nhận.

Nếu work context kết thúc cùng lúc goroutine gửi kết quả, nhánh work.Done thử đọc kết quả đã nằm trong buffer trước để không bỏ một kết quả vừa hoàn tất. Fetch vẫn phải hợp tác với deadline của work context, và service thật còn cần nối công việc này với quá trình tắt service.


## Đáp án bài tập 2

**Tình huống:** Leader disconnect trong khi hai followers còn đợi snapshot. Nên hủy fetch ngay không? Có được dùng cùng cách cho thao tác đổi mật khẩu?

Không nên hủy fetch chỉ vì leader disconnect nếu follower vẫn còn cần snapshot. Mỗi caller có thể dừng chờ theo context riêng, trong khi read dùng deadline riêng để hoàn tất cho những người còn đợi. Nếu thiết kế theo dõi được số waiter, hệ thống có thể chọn hủy khi không còn ai cần; đó là quy tắc bổ sung chứ không tự có từ WithoutCancel.

Đổi mật khẩu là write và không nên tự áp dụng cách tách context của read. Khi caller hủy, thao tác có thể đã ghi hoặc sắp ghi, nên cần biết ai chịu trách nhiệm hoàn tất và cách xác định kết quả sau đó. Lab chỉ minh họa vòng đời của một read, chưa phải coalescer nhiều người đợi và chưa cung cấp quy tắc cho write nhạy cảm.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session063

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

type Fetch func(context.Context) (string, error)
type fetchResult struct {
	v   string
	err error
}

func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	if err := caller.Err(); err != nil {
		return "", err
	}
	if budget <= 0 {
		return "", errors.New("positive shared budget required")
	}
	// Reads only: detach cancellation and bound the independent shared work.
	work, cancel := context.WithTimeout(context.WithoutCancel(caller), budget)
	result := make(chan fetchResult, 1)
	go func() { defer cancel(); v, err := fetch(work); result <- fetchResult{v, err} }()
	select {
	case <-caller.Done():
		return "", caller.Err()
	case r := <-result:
		return r.v, r.err
	case <-work.Done():
		// Completion also cancels work for cleanup. Prefer its buffered result
		// when completion and cancellation become ready together.
		select {
		case r := <-result:
			return r.v, r.err
		default:
			return "", work.Err()
		}
	}
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

func TestContracts(t *testing.T) {
	initial, initialErr := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ready", nil })
	if initial != "ready" || initialErr != nil {
		t.Fatal(initial, initialErr)
	}

	caller, cancel := context.WithCancel(context.Background())
	entered := make(chan context.Context, 1)
	release := make(chan struct{})
	finished := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := SharedFetch(caller, time.Minute, func(work context.Context) (string, error) {
			entered <- work
			<-release
			defer close(finished)
			return "ok", work.Err()
		})
		done <- err
	}()
	work := <-entered
	if _, ok := work.Deadline(); !ok {
		t.Fatal("shared fetch unbounded")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if work.Err() != nil {
		t.Fatal("caller cancelled shared read")
	}
	close(release)
	<-finished
	if _, err := SharedFetch(context.Background(), 0, func(context.Context) (string, error) { t.Error("invalid budget fetched"); return "", nil }); err == nil {
		t.Fatal("zero budget accepted")
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := SharedFetch(ctx, time.Second, func(context.Context) (string, error) { t.Error("cancelled caller fetched"); return "", nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	v, err := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ok", nil })
	if v != "ok" || err != nil {
		t.Fatal(v, err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
