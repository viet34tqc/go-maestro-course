# Session 086 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Có thể để provider device inventory là bắt buộc, còn diagnostics optional. Khi diagnostics timeout, response phải ghi rõ thiếu diagnostics, tránh dùng zero value như thể đó là dữ liệu thật. Nếu API replicas chưa hết CPU mà latency tăng, kiểm tra pool wait, upstream latency, DB locks và limits phía provider; thêm replicas có thể làm contention nặng hơn.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session086

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "fmt"
    "time"
)

func CriticalPath(branches []time.Duration, overhead time.Duration)(time.Duration,error) {
    if overhead<0 { return 0,fmt.Errorf("negative overhead") }
    var longest time.Duration
    for _,d:=range branches { if d<0 { return 0,fmt.Errorf("negative duration") }; if d>longest { longest=d } }
    return longest+overhead,nil
}
```

## Tests

### `solution_test.go`

```go
package solution
import (
    "testing"
    "time"
)
func TestSolution(t *testing.T) {
d,err:=CriticalPath([]time.Duration{80*time.Millisecond,120*time.Millisecond},10*time.Millisecond)
if err!=nil || d!=130*time.Millisecond { t.Fatal(d,err) }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
