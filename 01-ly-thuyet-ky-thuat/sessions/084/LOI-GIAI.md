# Session 084 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Capacity mục tiêu mỗi instance là 400 × 0,75 = 300 RPS. Cần ceil(1200/300) = 4 instances khỏe; để vẫn có 4 khi mất một, cần 5 trước khi sự cố xảy ra, giả sử tải phân phối đều và dependencies còn đủ capacity. Phép tính chưa tính thời gian autoscaling hoặc việc một vùng mất toàn bộ instances.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session084

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "fmt"
    "math"
)

func Replicas(peak, capacity int, utilization float64) (int,error) {
    if peak<0 || capacity<=0 || !(utilization>0 && utilization<=1) { return 0,fmt.Errorf("invalid capacity inputs") }
    return int(math.Ceil(float64(peak)/(float64(capacity)*utilization))),nil
}
```

## Tests

### `solution_test.go`

```go
package solution
import (
    "testing"
)
func TestSolution(t *testing.T) {
n,err:=Replicas(1200,400,0.75); if err!=nil || n!=4 { t.Fatal(n,err) }
if _,err:=Replicas(10,0,0.75); err==nil { t.Fatal("capacity must be positive") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
