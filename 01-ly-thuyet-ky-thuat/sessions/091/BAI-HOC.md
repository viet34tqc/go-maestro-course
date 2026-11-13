# Session 091 — SLI, SLO, load testing và kiểm chứng thiết kế

**Nhóm:** System design. Đọc sau [Session 090](../090/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Chuyển mục tiêu thành phép đo, đọc error budget và nhận ra giới hạn của benchmark. Chọn load test để kiểm chứng một giả định cụ thể.

## 2. Fundamental concepts

SLI là chỉ số bạn thực sự đo, chẳng hạn tỷ lệ requests thành công đủ nhanh. SLO là mục tiêu cho SLI trong một cửa sổ thời gian hoặc tập events đã định. SLA là cam kết với bên sử dụng, có thể kèm điều khoản; không nên dùng ba tên như những từ đồng nghĩa.

Với request-based availability SLO 99,9% trên một triệu requests hợp lệ, error budget theo số events là 1.000 requests không đạt. Định nghĩa “hợp lệ” và “không đạt” phải rõ: lỗi do service, timeout, và một số mã client error có thể được phân loại khác nhau theo contract. Không được đổi mẫu đo tùy ý để dashboard đẹp hơn.

Load test cần workload đại diện: read/write ratio, payload size, cache hit/miss và độ trễ upstream. Closed-loop test với số clients cố định có thể tự giảm tốc gửi khi service chậm; nếu mục tiêu là chịu một arrival rate, cần mô hình phù hợp và đo cả requests không gửi hoặc bị drop. Quan sát latency distribution, errors, queue wait, CPU, memory và DB pool để tìm bottleneck, rồi chỉ đổi một giả thuyết chính mỗi lần thử.

## 3. Mental model

Thiết kế đưa ra dự đoán; measurements kiểm tra dự đoán ấy. Trước mỗi test, viết điều bạn muốn chứng minh và kết quả nào sẽ khiến bạn bác bỏ giả định hiện tại.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    total:=1000000
    allowedFailures:=total/1000
    actualFailures:=400
    fmt.Println("remaining failed requests:",allowedFailures-actualFailures)
}
// Output:
// remaining failed requests: 600
```

Đây là request-based budget cho SLO giả định 99,9%. Nó không tự chuyển thành downtime theo phút nếu traffic thay đổi theo thời gian; muốn time-based SLI thì phải định nghĩa phép đo khác.

## 5. Why & Trade-offs

Theo dõi mọi thứ gây tốn kém và tăng noise; chỉ đo averages lại che mất tail latency. Chọn signals gắn với trải nghiệm người dùng, sau đó thêm diagnostics đủ để điều tra khi signal xấu đi. Không đưa user IDs tùy ý vào metric labels vì cardinality có thể tăng rất lớn.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
