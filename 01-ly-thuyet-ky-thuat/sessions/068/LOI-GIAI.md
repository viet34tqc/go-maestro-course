# Session 068 — Lời giải: Realtime connection lifecycle

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Forward(ctx context.Context, in <-chan string, out chan<- string) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	defer close(out)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case v, ok := <-in:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- v:
			}
		}
	}
}
```

Forward đóng output bằng defer vì nó là phía gửi duy nhất và cần kết thúc channel trên mọi đường thoát. Trong vòng lặp, cả lúc chờ input lẫn lúc gửi value đều có nhánh ctx.Done, nên downstream biến mất không làm goroutine mắc mãi ở bước gửi. Khi input đóng bình thường, hàm kết thúc không lỗi sau những value đã nhận. Producer vẫn chịu trách nhiệm đóng input; Forward không đóng channel thuộc phía gửi khác.


## Đáp án bài tập 2

**Tình huống:** Downstream ngừng đọc trong lúc pump đang gửi. Cancel có giải phóng goroutine không? Ai đóng output và ai đóng input?

Cancel có thể giải phóng pump nếu lệnh gửi cũng nằm trong select cùng ctx.Done. Khi downstream không đọc nữa, nhánh gửi không sẵn sàng nhưng nhánh hủy vẫn giúp hàm thoát. Chỉ kiểm tra context ở đầu vòng lặp sẽ không đủ nếu sau đó hàm kẹt ở một lệnh gửi thông thường.

Producer đóng input khi không còn gửi dữ liệu, còn pump là sender của output nên đóng output sau khi nó dừng. Receiver không tự đóng channel mà bên khác vẫn có thể gửi vào. Test nên để output không có consumer, gọi cancel rồi đợi tín hiệu pump đã kết thúc; như vậy kiểm tra được việc giải phóng mà không dựa vào sleep.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session068

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

// Forward models a stream pump, not WebSocket framing or reconnect delivery.
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	defer close(out)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case v, ok := <-in:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- v:
			}
		}
	}
}

func main() {
	in := make(chan string, 1)
	out := make(chan string, 1)
	in <- "event"
	close(in)
	err := Forward(context.Background(), in, out)
	fmt.Println(<-out, err)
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
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	in := make(chan string, 2)
	out := make(chan string, 2)
	in <- "a"
	in <- "b"
	close(in)
	if err := Forward(context.Background(), in, out); err != nil {
		t.Fatal(err)
	}
	if <-out != "a" || <-out != "b" {
		t.Fatal("order")
	}
	if _, ok := <-out; ok {
		t.Fatal("out not closed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	blocked := make(chan string)
	src := make(chan string, 1)
	src <- "x"
	done := make(chan error, 1)
	go func() { done <- Forward(ctx, src, blocked) }()
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
	if _, ok := <-blocked; ok {
		t.Fatal("closed output expected")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
