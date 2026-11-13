# Session 087 — Consistency, replication lag và concurrent writes

**Nhóm:** System design. Đọc sau [Session 086](../086/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Phân biệt stale reads với lost updates; hiểu consistency là một phần của API contract. Dùng version check để bảo vệ một lần cập nhật.

## 2. Fundamental concepts

Khi write vào primary rồi đọc từ replica chưa nhận write đó, client có thể thấy dữ liệu cũ. Eventual consistency cho phép sự chậm trễ này nếu hệ thống sẽ hội tụ dưới các giả định đã chọn. Read-after-write yêu cầu client thấy write của mình ở lần đọc sau; có thể cần đọc primary, session routing hoặc version-aware reads tùy hệ thống.

Lost update là vấn đề khác: hai callers cùng đọc version 3, rồi mỗi người ghi một tên khác. Nếu chỉ ghi theo ID, người ghi sau có thể đè kết quả trước mà không biết. Optimistic concurrency control yêu cầu write có điều kiện version vẫn bằng 3; một write thành công tăng version, write còn lại nhận conflict và phải quyết định lại.

CAP nói về lựa chọn giữa consistency theo nghĩa linearizability và availability theo định nghĩa của mô hình khi network partition xảy ra. Nó không phải quy tắc “luôn chọn tùy ý hai trong ba” cho mọi thời điểm. Với dữ liệu thanh toán, bạn có thể từ chối ghi ở phía không đủ quyền quyết định; với một số dữ liệu hiển thị, chấp nhận stale reads có thể hợp lý hơn. Mỗi loại operation cần requirement riêng.

## 3. Mental model

Mỗi response là một lời hứa về phiên bản dữ liệu caller được thấy. Hãy tách câu hỏi “tôi đọc mới tới đâu?” khỏi câu hỏi “write của tôi có đè lên thay đổi chưa biết không?”.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    version:=3
    expectedA,expectedB:=3,3
    if version==expectedA { version++ }
    fmt.Println("B can write:",version==expectedB)
    fmt.Println("current version:",version)
}
// Output:
// B can write: false
// current version: 4
```

B bị từ chối vì A đã thay đổi version. Trong database, kiểm tra và cập nhật phải cùng một conditional statement hoặc cơ chế transaction phù hợp; kiểm tra ở Go rồi UPDATE vô điều kiện vẫn có race.

## 5. Why & Trade-offs

Stronger consistency thường cần thêm coordination, có thể tăng latency hoặc giảm khả năng phục vụ khi mất liên lạc. Eventual consistency đòi hỏi UI và workflow chấp nhận dữ liệu cũ, cùng cơ chế xử lý conflicts. Không có lựa chọn tốt nhất cho mọi dữ liệu.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
