# Session 092 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

Một đáp án hợp lý bắt đầu với GET /devices và POST /report-jobs; DB có devices, jobs và idempotency records đều mang tenant scope. Sơ đồ là client → identity boundary → HTTP service → DB/providers, với worker đọc jobs. Failure scenarios gồm provider diagnostics timeout, DB unavailable và client retry sau khi write đã commit. Policy có thể là partial response cho diagnostics, fail rõ cho dữ liệu bắt buộc, và replay kết quả idempotent cho retry đúng payload.

Tín hiệu đổi thiết kế có thể là p95 upstream vượt budget, pool wait chiếm phần lớn latency hoặc số jobs tồn đọng vượt mục tiêu completion time trong nhiều cửa sổ. Đừng chỉ viết “khi hệ thống lớn”: cần threshold đã chọn cùng cách đo. Rollout cache nên bắt đầu với scope nhỏ, theo dõi hit/miss và correctness; rollback phải có khả năng bypass cache mà không làm vượt quota upstream.

Hàm key dưới đây chỉ tạo identity không nhập nhằng; không thực hiện authentication hay authorization. Cả tenant và resource vẫn phải được kiểm tra quyền trước khi lấy dữ liệu.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session092

go 1.25.0
```

### `solution.go`

```go
package solution
import (
    "fmt"
    "encoding/json"
)

func ScopedCacheKey(tenant,resource string)(string,error) {
    if tenant=="" || resource=="" { return "",fmt.Errorf("tenant and resource required") }
    value,err:=json.Marshal([2]string{tenant,resource}); return string(value),err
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
a,_:=ScopedCacheKey("a:b","c"); b,_:=ScopedCacheKey("a","b:c")
if a==b { t.Fatal("ambiguous key") }
if _,err:=ScopedCacheKey("","r1"); err==nil { t.Fatal("tenant required") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
