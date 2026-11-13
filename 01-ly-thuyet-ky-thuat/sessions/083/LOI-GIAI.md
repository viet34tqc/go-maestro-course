# Session 083 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Một bộ yêu cầu có thể là: tạo device, đổi tên và liệt kê theo tenant. Mục tiêu vận hành minh họa: 95% API đọc dưới 300 ms tại 500 RPS, không mất một write đã báo thành công khi process restart, và restore được bản backup trong 30 phút. Các con số là giả định cho bài học, cần được xác nhận với người dùng và vận hành.

Hàm bài tập chỉ kiểm tra một tập samples, không đo capacity. Năm requests có thể không tạo contention hoặc làm đầy pool; để chứng minh peak load cần workload đại diện, thời gian đo đủ dài và quan sát errors cùng resource usage.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session083

go 1.25.0
```

### `solution.go`

```go
package solution

func MeetsLatency(samples []int, thresholdMS int, requiredRatio float64) bool {
    if len(samples)==0 || thresholdMS<0 || !(requiredRatio>0 && requiredRatio<=1) { return false }
    good:=0
    for _, ms:=range samples { if ms<0 { return false }; if ms<=thresholdMS { good++ } }
    return float64(good)/float64(len(samples)) >= requiredRatio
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
if !MeetsLatency([]int{100,200,400},300,0.6) { t.Fatal("expected pass") }
if MeetsLatency(nil,300,0.9) || MeetsLatency([]int{-1},300,0.9) { t.Fatal("invalid samples") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
