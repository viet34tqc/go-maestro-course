# Session 087 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Stale read có thể xuất hiện khi client đọc replica ngay sau khi write primary; lost update xuất hiện khi hai writers cùng dựa trên state cũ. Tự lấy version mới rồi ghi đè sẽ bỏ qua lý do dùng version check: có thể xóa quyết định của người khác. Caller cần đọc lại, merge theo nghiệp vụ hoặc để người dùng xác nhận.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session087

go 1.25.0
```

### `solution.go`

```go
package solution

type Record struct { Name string; Version int }
func Rename(current Record, expected int, name string)(Record,bool) {
    if current.Version!=expected || name=="" { return current,false }
    current.Name=name; current.Version++; return current,true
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
original:=Record{"old",3}; updated,ok:=Rename(original,3,"new")
if !ok || updated.Version!=4 || original.Name!="old" { t.Fatal(updated,ok) }
if got,ok:=Rename(updated,3,"stale"); ok || got!=updated { t.Fatal(got,ok) }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
