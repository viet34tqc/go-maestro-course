# Session 033 — Lời giải: Synchronization primitives và memory model

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func SumParallel(values []int, workers int) (int, error)
```

Từ chối workers không dương, rồi chia input cho worker theo bước nhảy bằng số worker. Mỗi worker cộng phần dữ liệu của mình vào biến cục bộ trước, sau đó gọi phương thức Counter có khóa để cộng vào tổng chung. Cách này không để nhiều worker trực tiếp sửa total cùng lúc.

Gọi Add trước khi khởi chạy và đặt defer Done trong từng goroutine. Chỉ đọc kết quả cuối sau Wait. Không copy Counter sau khi nó đã được dùng, vì mutex và các giá trị atomic bên trong phải giữ nguyên đối tượng đồng bộ. Nếu đọc observed và total trong lúc còn ghi, hai lần đọc riêng không tạo thành một snapshot chung, dù từng lần đọc đều an toàn.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b16
```

## Đáp án bài tập 2

Đặt Add trong goroutine tạo ra khoảng thời gian mà công việc đã được lên lịch nhưng Wait chưa biết nó tồn tại. Wait có thể thấy bộ đếm 0 rồi trả sớm. Chuyển Add ra trước go để việc đăng ký luôn xảy ra trước khi bên gọi bắt đầu chờ.

Reader không ghi dữ liệu vẫn có thể gây race với writer, nên nó cần dùng cùng mutex hoặc cơ chế atomic được thiết kế nhất quán. Atomic bảo vệ từng thao tác, không tự khiến nhiều biến thành một ảnh chụp chung. Một lần -race xanh chỉ cho biết lần chạy ấy chưa phát hiện race, không thay cho việc xác định đúng điểm đồng bộ.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `0 <nil>` và `true`.

Input rỗng có tổng 0 và không gây lỗi khi workers hợp lệ. Lời gọi có workers bằng 0 bị từ chối nên phép kiểm tra err khác nil in true.

## Đáp án tìm và sửa lỗi

Chuyển wg.Add ra trước câu lệnh go để main biết công việc tồn tại trước khi có thể chạy Wait. Mọi reader của total trong lúc worker hoạt động cần dùng cùng mutex. Test không nên dùng sleep để đoán worker đã chạy; hãy dùng channel hoặc WaitGroup làm mốc đồng bộ.

Bạn có thể đối chiếu [bài học](../033/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session033

go 1.25.0
```

### `main.go`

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
	if workers < 1 {
		return 0, errors.New("workers must be positive")
	}
	var c Counter
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			for i := offset; i < len(values); i += workers {
				c.Add(values[i])
			}
		}(worker)
	}
	wg.Wait()
	total, _ := c.Snapshot()
	return total, nil
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"sync"
	"testing"
)

func TestSumParallel(t *testing.T) {
	for _, workers := range []int{1, 2, 7} {
		got, err := SumParallel([]int{2, -5, 8, 0}, workers)
		if got != 5 || err != nil {
			t.Fatal(got, err)
		}
	}
	if _, err := SumParallel(nil, 0); err == nil {
		t.Fatal("workers")
	}
	var c Counter
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Add(2); c.Snapshot() }()
	}
	wg.Wait()
	total, count := c.Snapshot()
	if total != 40 || count != 20 || c.label != "requests" {
		t.Fatal(total, count, c.label)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
