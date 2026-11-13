# Session 088 — Async jobs, delivery guarantees và outbox

**Nhóm:** System design. Đọc sau [Session 087](../087/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Thiết kế request nhận job, theo dõi trạng thái và xử lý duplicate delivery. Hiểu vì sao queue không tự bảo đảm side effect chỉ xảy ra một lần.

## 2. Fundamental concepts

Giả sử việc xuất báo cáo mất một phút. Giữ HTTP request mở suốt thời gian đó có thể không phù hợp; API có thể tạo job và trả job ID, rồi worker xử lý sau. Accepted chỉ nói hệ thống đã nhận công việc theo contract, không có nghĩa báo cáo đã hoàn thành. Caller cần nơi đọc trạng thái queued, running, succeeded hoặc failed.

Với at-least-once delivery, một message có thể được gửi lại, chẳng hạn worker đã ghi kết quả nhưng mất kết nối trước khi ACK. Consumer cần idempotency dựa trên identity ổn định của event hoặc business operation. Chỉ nhớ ID trong RAM sẽ mất sau restart; ghi dedup record trước side effect cũng có thể làm mất việc nếu crash ở giữa. Cần thiết kế transaction hoặc dùng idempotency contract của nơi thực hiện side effect.

Transactional outbox giải quyết việc business write và ý định publish phải được lưu cùng transaction. Publisher đọc outbox và có thể publish trùng; consumer vẫn cần xử lý duplicates. Ordering cũng phải có phạm vi: thứ tự theo một account hoặc aggregate thường thực tế hơn thứ tự toàn cục. Nếu workflow qua nhiều services, saga có thể dùng các bước bù, nhưng compensation là hành vi nghiệp vụ chứ không phải rollback xuyên mạng tự động.

## 3. Mental model

Đi theo các mốc crash: trước commit, sau commit, sau gửi message, sau side effect và trước ACK. Ở mỗi mốc, hỏi retry có làm mất việc hoặc làm lại một tác động không.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    seen:=map[string]bool{}
    applied:=0
    for _, id:=range []string{"e1","e1","e2"} {
        if seen[id] { continue }
        seen[id]=true
        applied++
    }
    fmt.Println(applied)
}
// Output:
// 2
```

Ví dụ chạy tuần tự trong một process để minh họa dedup. Nó không có durable storage, transaction hoặc external side effect, vì vậy không chứng minh exactly-once execution trong production.

## 5. Why & Trade-offs

Async jobs giúp request phản hồi sớm và hấp thụ burst có giới hạn, đổi lại có queue delay, job state và recovery. Nếu thao tác nhanh và caller cần kết quả ngay, synchronous call thường đơn giản hơn. Một queue không giới hạn chỉ trì hoãn việc hệ thống thừa nhận quá tải.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
