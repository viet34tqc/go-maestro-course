# Session 085 — Lời giải

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án

API có thể là GET /devices/{id}; handler lấy tenant từ principal đã xác minh rồi truyền cả tenant và id cho query `WHERE tenant_id=$1 AND device_id=$2`. Unique constraint trên cặp đó bảo vệ tính duy nhất, còn authorization vẫn phải kiểm tra quyền đọc device. Index giúp tìm nhanh, không tự chứng minh caller có quyền truy cập.

## Code lời giải đầy đủ

### `go.mod`

```text
module example.com/study/session085

go 1.25.0
```

### `solution.go`

```go
package solution

type DeviceKey struct { Tenant,ID string }
func Lookup(data map[DeviceKey]string, tenant,id string)(string,bool) {
    if tenant=="" || id=="" { return "",false }
    value,ok:=data[DeviceKey{tenant,id}]; return value,ok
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
data:=map[DeviceKey]string{{"a","r1"}:"A",{"b","r1"}:"B"}
if v,ok:=Lookup(data,"a","r1"); !ok || v!="A" { t.Fatal(v,ok) }
if _,ok:=Lookup(data,"c","r1"); ok { t.Fatal("cross-tenant fallback") }
}
```

## Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.
