# Session 033 — Bài tập: Synchronization primitives và memory model

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func SumParallel(values []int, workers int) (int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- SumParallel yêu cầu workers dương và chia input theo bước nhảy workers. Kết quả phải đúng với số âm lẫn input rỗng.
- Phải gọi Add trước khi tạo goroutine, bảo đảm Done chạy ở mọi đường kết thúc và Wait trước khi đọc kết quả cuối.
- Không copy Counter sau khi đã dùng. Khi có truy cập đồng thời, mọi lần đọc hoặc ghi total phải theo cùng cơ chế khóa.


### Bài tập 2 — Giải thích

Đặt WaitGroup.Add bên trong goroutine có thể gây lỗi gì? Reader chỉ đọc total mà không khóa có an toàn không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../033/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
total, err := SumParallel([]int{5, -8, 3}, 9)
fmt.Println(total, err)
_, err = SumParallel(nil, 0)
fmt.Println(err != nil)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
go func() {
	wg.Add(1)
	defer wg.Done()
	counter.Add(1)
}()
wg.Wait()
fmt.Println(counter.Snapshot())
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type Counter struct {
	mu       sync.RWMutex
	total    int
	observed atomic.Int64
	init     sync.Once
	label    string
}

func (c *Counter) Add(n int) {
	c.init.Do(func() { c.label = "requests" })
	c.mu.Lock()
	c.total += n
	c.mu.Unlock()
	c.observed.Add(1)
}
func (c *Counter) Snapshot() (int, int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.total, c.observed.Load()
}

func SumParallel(values []int, workers int) (int, error) {
	panic("exercise not implemented")
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Once{}
	_ = atomic.Int64{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
