# Session 057 — Lời giải: Bounded fan-out và partial success

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func FanOut(ctx context.Context, jobs []Job, limit int) ([]Result, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Tình huống:** Ba provider trả success, timeout và empty success. Response nên biểu diễn thế nào? Vì sao empty success khác timeout?

Nếu API cho phép trả kết quả một phần, response nên giữ dữ liệu provider thành công và kèm lỗi timeout của provider chưa trả lời. Provider trả danh sách rỗng vẫn là thành công vì nó đã hoàn tất việc tìm và báo không có bản ghi. Timeout lại nghĩa là chưa biết provider có dữ liệu hay không, nên không được biểu diễn giống một danh sách rỗng đầy đủ.

Nếu một màn hình chỉ có ý nghĩa khi đủ mọi provider, endpoint có thể chọn fail toàn bộ theo quy tắc đã công bố. Test cần tạo đủ ba loại kết quả, kiểm tra dữ liệu thành công không bị xóa và lỗi còn gắn đúng provider. Dù lựa chọn trả một phần hay tất cả, giới hạn số cuộc gọi và deadline vẫn cần được giữ để một provider chậm không chiếm worker mãi.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session057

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
