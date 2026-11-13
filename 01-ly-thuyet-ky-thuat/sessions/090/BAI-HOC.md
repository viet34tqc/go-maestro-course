# Session 090 — Backup, restore, failover: dữ liệu nào có thể mất?

**Nhóm:** System design. Đọc sau [Session 089](../089/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Phân biệt availability với durability. Diễn đạt RPO và RTO, rồi đánh giá thiết kế bằng một kịch bản khôi phục cụ thể.

## 2. Fundamental concepts

Replication giúp có thêm bản dữ liệu để phục vụ hoặc failover, nhưng một lệnh xóa nhầm có thể được replicate sang mọi bản. Backup giữ các điểm khôi phục riêng; muốn biết backup có dùng được, cần thực hiện restore và kiểm tra dữ liệu. Có file backup tồn tại chưa đủ bằng chứng về recovery.

RPO, Recovery Point Objective, mô tả mức mất dữ liệu theo thời gian mà nghiệp vụ chấp nhận. RTO, Recovery Time Objective, là mục tiêu thời gian khôi phục. Nếu backup thành công cuối cùng lúc 10:00 và sự cố lúc 10:20, chỉ dựa vào backup đó có thể mất 20 phút dữ liệu. WAL hoặc cơ chế point-in-time recovery có thể giảm phần mất, nhưng phải được lưu và restore đúng; con số RPO mong muốn không tự biến thành guarantee.

Failover sang replica cần tránh split-brain, nơi hai phía cùng nghĩ mình được ghi. Sau failover, clients cũng cần tìm đúng primary mới và xử lý connections cũ. Trong một recovery drill, đo cả thời gian phát hiện, chuẩn bị resource, restore, kiểm tra và mở lại traffic. Quy trình thủ công chưa được diễn tập có thể dài hơn nhiều so với thời gian copy dữ liệu.

## 3. Mental model

Đặt mình vào thời điểm dữ liệu chính không dùng được. Bạn có bản nào, mới tới lúc nào, ai có quyền ghi, và mất bao lâu trước khi người dùng làm việc lại? Đi theo chuỗi đó để kiểm tra recovery plan.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import ("fmt";"time")
func main() {
    backup:=time.Date(2026,1,1,10,0,0,0,time.UTC)
    incident:=backup.Add(20*time.Minute)
    fmt.Println("possible data-loss window:",incident.Sub(backup))
}
// Output:
// possible data-loss window: 20m0s
```

Ví dụ tính khoảng từ recovery point tới sự cố, không đo thời gian restore. Hai phép đo này trả lời hai câu hỏi khác nhau và đều cần có trong kế hoạch.

## 5. Why & Trade-offs

Backup thường xuyên hơn giảm khoảng mất dữ liệu nhưng tăng IO, storage và chi phí vận hành. Multi-region có thể tăng khả năng chịu sự cố vùng, đồng thời làm replication, latency và failover phức tạp hơn. Chọn theo yêu cầu mất dữ liệu và thời gian ngừng dịch vụ chấp nhận được.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
