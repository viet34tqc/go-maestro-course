# Session 059 — Lời giải: Telemetry, queues và backpressure

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Admit(q *Queue, item string) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Admit(q *Queue, item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Capacity <= 0 || len(q.Items) >= q.Capacity {
		q.Dropped++
		return false
	}
	q.Items = append(q.Items, item)
	q.Accepted++
	return true
}
```

Admit giữ mutex trong toàn bộ bước kiểm tra chỗ trống và cập nhật queue để hai caller không cùng chiếm một chỗ còn lại. Nếu capacity không dương hoặc queue đã đầy, hàm tăng Dropped rồi trả false mà không thêm item. Nếu còn chỗ, nó thêm đúng một item và tăng Accepted trước khi nhả khóa. Nhờ vậy bộ đếm và độ dài queue mô tả cùng một quyết định nhận việc.


## Đáp án bài tập 2

**Tình huống:** Queue ghi audit đầy. Có nên drop rồi trả 200 để user flow không bị ảnh hưởng? Labels nào nên đưa vào metric?

Câu trả lời phụ thuộc yêu cầu của audit, nhưng không nên tự giả định mất audit là chấp nhận được. Nếu thao tác chỉ được thành công khi audit đã được ghi hoặc giao bền vững, queue đầy phải dẫn tới durable handoff hoặc lỗi rõ ràng. Trả 200 rồi âm thầm bỏ event sẽ làm phía gọi tin rằng yêu cầu đã hoàn tất dù bằng chứng bắt buộc đã mất.

Nếu loại telemetry này cho phép bỏ, cần đếm dropped và theo dõi queue để người vận hành biết đang mất bao nhiêu dữ liệu. Labels dùng route template, provider hoặc nhóm lỗi hữu hạn để số series không tăng theo từng request. Request ID và chi tiết người dùng nên ở log có quyền truy cập và thời gian giữ phù hợp, không ở label metric.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session059

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Queue struct {
	mu                sync.Mutex
	Items             []string
	Capacity          int
	Accepted, Dropped int
}

func Admit(q *Queue, item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Capacity <= 0 || len(q.Items) >= q.Capacity {
		q.Dropped++
		return false
	}
	q.Items = append(q.Items, item)
	q.Accepted++
	return true
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

func TestContracts(t *testing.T) {
	q := &Queue{Capacity: 2}
	if !Admit(q, "a") || !Admit(q, "b") || Admit(q, "c") {
		t.Fatal("capacity policy")
	}
	if q.Accepted != 2 || q.Dropped != 1 || fmt.Sprint(q.Items) != "[a b]" {
		t.Fatal(q)
	}
	zero := &Queue{}
	if Admit(zero, "x") || zero.Dropped != 1 {
		t.Fatal("zero capacity must reject")
	}
	q2 := &Queue{Capacity: 3}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); Admit(q2, "event") }()
	}
	wg.Wait()
	if q2.Accepted != 3 || q2.Dropped != 17 {
		t.Fatal(q2)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
