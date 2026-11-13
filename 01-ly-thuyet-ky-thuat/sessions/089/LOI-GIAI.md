# Session 089 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Có thể trả inventory và đánh dấu diagnostics unavailable nếu diagnostics optional. POST có thể đã được upstream commit trước khi response mất trên mạng; retry mù có thể tạo tác động lần hai. Cần idempotency key hoặc operation status có identity ổn định. Budget planner không thay context và không tự thực hiện retry policy.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session089

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "time"
)

func FitsBudget(budget,attempt,backoff,reserve time.Duration, attempts int) bool {
    if attempts<=0 || budget<0 || attempt<0 || backoff<0 || reserve<0 { return false }
    return time.Duration(attempts)*attempt+time.Duration(attempts-1)*backoff+reserve<=budget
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
if !FitsBudget(time.Second,300*time.Millisecond,100*time.Millisecond,150*time.Millisecond,2) { t.Fatal("850ms fits") }
if FitsBudget(time.Second,800*time.Millisecond,0,0,2) { t.Fatal("1600ms exceeds") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
