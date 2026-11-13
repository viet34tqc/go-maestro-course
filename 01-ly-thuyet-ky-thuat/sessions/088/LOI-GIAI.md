# Session 088 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

API có thể nhận POST /report-jobs với idempotency key, trả job ID; GET /report-jobs/{id} trả state và link kết quả khi sẵn sàng. Idempotency key phải có scope tenant và cần kiểm tra payload tương ứng. Publisher crash ở mốc đã gửi nhưng chưa đánh dấu có thể gửi lại cùng event; consumer phải chịu được duplicate. Việc ghi “đã gửi” trước khi publish lại có nguy cơ mất message khi crash.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session088

go 1.25.0
```

### `solution.go`

```go
package solution

func UniqueEvents(ids []string) []string {
    seen:=map[string]bool{}; out:=[]string{}
    for _,id:=range ids { if id=="" || seen[id] { continue }; seen[id]=true; out=append(out,id) }
    return out
}
```

## Tests

### `solution_test.go`

```go
package solution
import (
    "testing"
    "strings"
)
func TestSolution(t *testing.T) {
got:=UniqueEvents([]string{"e2","e1","e2","","e3"})
if strings.Join(got,",")!="e2,e1,e3" { t.Fatal(got) }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
