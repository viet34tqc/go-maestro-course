# Session 089 — Reliability: timeout budgets và failure modes

**Nhóm:** System design. Đọc sau [Session 088](../088/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Tính thời gian tối đa dành cho attempts, backoff và response. Thiết kế cách giảm chức năng khi dependency lỗi mà không gây retry storm.

## 2. Fundamental concepts

Một request có deadline 1 giây nhưng gọi ba attempts, mỗi attempt timeout 800 ms, đã có thiết kế không khớp ngân sách ngay từ đầu. Timeout budget là phần thời gian bạn phân chia cho queue wait, connection, upstream processing, retries và trả kết quả. Mọi retry phải còn nằm trong deadline tổng và chỉ thực hiện khi operation an toàn để thử lại.

Retry storm xảy ra khi nhiều callers đồng loạt gọi lại một dependency đang yếu. Backoff giãn các lần thử; jitter làm chúng bớt trùng thời điểm. Circuit breaker tạm ngừng gọi khi quan sát đủ lỗi, còn bulkhead giới hạn phần resource mà một dependency có thể chiếm. Các kỹ thuật này cần threshold và recovery behavior rõ ràng, không phải thêm vào là tự có reliability.

Failure modes gồm dependency timeout, partial outage, pool exhaustion và slow consumer. Với realtime dashboard, giữ mọi event cho consumer chậm có thể làm đầy RAM; có thể coalesce updates hoặc disconnect và yêu cầu lấy snapshot lại nếu contract cho phép. Graceful degradation cần thể hiện phần dữ liệu nào thiếu, thay vì âm thầm trả số 0 làm người dùng hiểu sai.

## 3. Mental model

Ngân sách thời gian giống số tiền đã có: chia cho các bước, không thể cấp nguyên số tiền đó cho từng bước nối tiếp. Với mỗi dependency, hỏi nó có thể tiêu hết bao nhiêu capacity của service khi gặp lỗi.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import ("fmt";"time")
func main() {
    budget:=time.Second
    total:=2*300*time.Millisecond+100*time.Millisecond+150*time.Millisecond
    fmt.Println("planned:",total)
    fmt.Println("within budget:",total<=budget)
}
// Output:
// planned: 850ms
// within budget: true
```

Hai attempts dùng tối đa 600 ms, backoff 100 ms, reserve 150 ms. Đây là kế hoạch worst-case giản lược; implementation vẫn cần context deadline thật để không vượt khi queue hoặc scheduler chậm hơn dự kiến.

## 5. Why & Trade-offs

Retries có thể khắc phục lỗi thoáng qua nhưng làm tăng tải và latency. Fail fast giữ capacity cho phần còn khỏe nhưng trả lỗi sớm hơn. Chọn theo SLO, tính idempotent của operation và khả năng chịu tải phía dependency.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
