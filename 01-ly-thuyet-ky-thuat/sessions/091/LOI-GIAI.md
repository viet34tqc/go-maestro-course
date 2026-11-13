# Session 091 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

SLI phải theo contract: có thể tách availability của dữ liệu bắt buộc khỏi completeness của diagnostics, thay vì gom thành một số che mất vấn đề. Benchmark chỉ đọc một hot key sẽ không thấy miss storm, upstream fan-out hoặc DB query mới; cần workload theo phân bố keys và miss rate thực tế. Budget âm cần giữ lại để thấy mức vi phạm, không tự ép về 0.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session091

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "fmt"
)

func RemainingBudget(total,failed,allowed int)(int,error) {
    if total<0 || failed<0 || allowed<0 || failed>total || allowed>total { return 0,fmt.Errorf("invalid counts") }
    return allowed-failed,nil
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
n,err:=RemainingBudget(1000,5,1); if err!=nil || n!=-4 { t.Fatal(n,err) }
if _,err:=RemainingBudget(10,11,1); err==nil { t.Fatal("invalid count") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
