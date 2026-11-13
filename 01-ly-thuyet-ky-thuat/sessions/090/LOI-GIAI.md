# Session 090 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Replication có thể sao chép luôn lệnh xóa nên không giữ một điểm quá khứ để quay lại. Drill có thể gồm chọn recovery point, dựng môi trường cô lập, khôi phục dữ liệu và logs cần thiết, kiểm tra record counts/constraints cùng truy vấn nghiệp vụ, rồi đo tổng thời gian và ghi lại các bước còn phụ thuộc thủ công. Không mở traffic trước khi xác minh quyền truy cập và tính đúng của dữ liệu.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session090

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "fmt"
    "time"
)

func LossWindow(last,incident time.Time)(time.Duration,error) {
    if incident.Before(last) { return 0,fmt.Errorf("incident precedes recovery point") }
    return incident.Sub(last),nil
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
now:=time.Unix(0,0); d,err:=LossWindow(now,now.Add(20*time.Minute))
if err!=nil || d!=20*time.Minute { t.Fatal(d,err) }
if _,err:=LossWindow(now,now.Add(-time.Second)); err==nil { t.Fatal("invalid chronology") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
