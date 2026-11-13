# Session 082 — Lời giải: Codegen, Compose, CI và Kubernetes deployment

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func(g *Gate) Drain(ctx context.Context) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (g *Gate) Drain(ctx context.Context) error {
	g.mu.Lock()
	if !g.draining {
		g.draining = true
		if g.active == 0 {
			close(g.done)
		}
	}
	done := g.done
	g.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

Drain chuyển gate sang draining dưới mutex để Enter không thể thêm request sau thời điểm bắt đầu chờ. Nếu chưa còn việc, lần chuyển đầu đóng done ngay; nếu còn request, Leave cuối là nơi đóng khi active về 0. Drain nhả mutex trước khi chờ để Leave vẫn có thể cập nhật active và báo hoàn tất. Context hủy chỉ kết thúc lần chờ, không mở lại admission hoặc cho lần Drain sau đóng channel lần nữa.


## Đáp án bài tập 2

**Câu hỏi:** Readiness false rồi kill ngay có bảo vệ requests đang chạy không?

Không, readiness=false không tự chờ handler đang chạy và cũng không lập tức xóa mọi đường routing tới pod. Nếu kill ngay, request cũ vẫn có thể bị cắt trước khi hoàn tất. Cần đóng cửa nhận việc mới, cho thay đổi routing lan truyền phù hợp rồi đợi công việc cũ trong grace period hữu hạn.

Khi hết hạn mới dùng force stop theo quy tắc service, đồng thời dừng HTTP, gRPC và WebSocket đúng cách. Đợi goroutine thoát rồi đóng tài nguyên, flush telemetry để không còn công việc dùng tài nguyên đã đóng hoặc mất span cuối. Test SIGTERM trong lúc có request thật đang chạy mới kiểm tra được quá trình này, còn unit test Gate chỉ chứng minh admission và cách chờ trong mô hình.

## Đáp án bài tập 3 — Đoán kết quả

```text
false
```

Không còn request đang chạy nên Drain đóng cửa nhận request và đóng done ngay. Enter sau đó thấy đang drain và trả false.

## Đáp án bài tập 4 — Tìm lỗi

Chỉ lần đầu chuyển sang draining được đóng done nếu active=0. Nếu còn việc, Leave cuối cùng đóng done. Tất cả quyết định này nằm dưới cùng mutex. Test Drain hai lần trên gate rỗng và trên gate có request; không được panic hoặc nhận việc mới sau drain.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session082

go 1.25.0
```

### `main.go`

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	active   int
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return false
	}
	g.active++
	return true
}
func (g *Gate) Leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == 0 {
		panic("unbalanced Leave")
	}
	g.active--
	if g.draining && g.active == 0 {
		close(g.done)
	}
}
func (g *Gate) Drain(ctx context.Context) error {
	g.mu.Lock()
	if !g.draining {
		g.draining = true
		if g.active == 0 {
			close(g.done)
		}
	}
	done := g.done
	g.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func main() { g := NewGate(); _ = g.Drain(context.Background()); fmt.Println(g.Enter()) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"context"
	"testing"
)

func TestDrain(t *testing.T) {
	g := NewGate()
	if !g.Enter() {
		t.Fatal("admission")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Drain(ctx) == nil {
		t.Fatal("active wait must cancel")
	}
	if g.Enter() {
		t.Fatal("accepted during drain")
	}
	g.Leave()
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestEmptyDrain(t *testing.T) {
	g := NewGate()
	if e := g.Drain(context.Background()); e != nil || g.Enter() {
		t.Fatal(e)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
