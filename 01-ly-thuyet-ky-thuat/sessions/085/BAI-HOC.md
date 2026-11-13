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

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
