# Session 085 — API và data model bắt đầu từ access patterns

**Nhóm:** System design. Đọc sau [Session 084](../084/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Từ một CRUD service, xác định dữ liệu cần đọc, tính duy nhất, indexes và pagination. Hiểu vì sao tenant phải là một phần của identity trong hệ thống multi-tenant.

## 2. Fundamental concepts

Access pattern mô tả cách ứng dụng đọc hoặc ghi dữ liệu: tìm device theo tenant và ID, liệt kê theo thời điểm tạo, hoặc đổi tên với version đã biết. Schema và indexes cần phục vụ những thao tác ấy. Một index có ích cho truy vấn tenant + thời gian không tự có ích tương đương cho mọi kiểu tìm kiếm.

Trong hệ thống multi-tenant, hai khách hàng có thể cùng có device ID là router-1. Vì vậy ID đơn lẻ chưa chắc là identity toàn cục. Primary key hoặc unique constraint có thể dùng cặp (tenant_id, device_id); query và JOIN cũng cần giữ scope tương ứng. Tenant của request phải đến từ identity đã xác minh, không chỉ từ body do client tự khai.

Pagination bằng cursor cần một thứ tự ổn định. Nếu sort theo created_at mà nhiều records cùng thời gian, thêm ID làm tie-breaker và đưa cả hai vào cursor. Cách này tránh bỏ sót do điều kiện cursor mơ hồ, nhưng không tạo snapshot nhất quán qua nhiều trang khi dữ liệu đang đổi. Chọn semantics theo nhu cầu của client, không theo tên “cursor” đơn thuần.

## 3. Mental model

Hãy bắt đầu bằng các câu hỏi ứng dụng cần trả lời, rồi thiết kế keys để truy cập đúng phạm vi. Data model không chỉ là danh sách fields; nó còn chứa các điều kiện dữ liệu phải luôn đáp ứng.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
type Key struct { Tenant, ID string }
func main() {
    names:=map[Key]string{{"alpha","r1"}:"Router A",{"beta","r1"}:"Router B"}
    fmt.Println(names[Key{"alpha","r1"}])
    fmt.Println(names[Key{"beta","r1"}])
}
// Output:
// Router A
// Router B
```

Hai entries cùng ID vẫn khác key vì Tenant khác nhau. Struct key cũng tránh nhập nhằng do nối chuỗi bằng separator khi dữ liệu đầu vào tự chứa separator đó.

## 5. Why & Trade-offs

SQL phù hợp khi bạn cần relations, constraints và transactions rõ ràng. Key-value store thuận tiện với lookup đơn giản nhưng bạn phải thiết kế các access patterns khác riêng. Object storage phù hợp blobs lớn; nó không thay database cho mọi truy vấn metadata.

## Thực hành

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Thiết kế endpoint đọc một device và query SQL tương ứng. Tenant được lấy từ đâu?
2. Implement `Lookup(data map[DeviceKey]string, tenant,id string)(string,bool)`, với DeviceKey gồm Tenant và ID. Không được fallback sang tenant khác; input tenant hoặc ID rỗng trả false.
3. Tại sao index theo ID đơn lẻ không thay được quy tắc tenant isolation?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

API có thể là GET /devices/{id}; handler lấy tenant từ principal đã xác minh rồi truyền cả tenant và id cho query `WHERE tenant_id=$1 AND device_id=$2`. Unique constraint trên cặp đó bảo vệ tính duy nhất, còn authorization vẫn phải kiểm tra quyền đọc device. Index giúp tìm nhanh, không tự chứng minh caller có quyền truy cập.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session085

go 1.25.0
```

#### `solution.go`

```go
package solution

type DeviceKey struct { Tenant,ID string }
func Lookup(data map[DeviceKey]string, tenant,id string)(string,bool) {
    if tenant=="" || id=="" { return "",false }
    value,ok:=data[DeviceKey{tenant,id}]; return value,ok
}
```

### Tests

#### `solution_test.go`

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

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
