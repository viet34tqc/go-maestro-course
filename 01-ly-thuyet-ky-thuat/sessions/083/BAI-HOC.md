# Session 083 — Requirements: thiết kế để đáp ứng điều gì?

**Nhóm:** System design. Đọc sau [các session architecture](../../README.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Phân biệt functional requirements với non-functional requirements. Biến một câu như “hệ thống phải nhanh” thành mục tiêu có thể kiểm tra, và ghi rõ điều chưa cần làm.

## 2. Fundamental concepts

Giả sử bạn được yêu cầu làm API quản lý devices. Functional requirement mô tả hành vi: tạo device, đọc danh sách, đổi tên. Non-functional requirement mô tả điều kiện phục vụ các hành vi ấy: chịu bao nhiêu requests mỗi giây, phản hồi trong bao lâu, dữ liệu có được phép mất không. Nếu chưa biết các điều kiện này, việc chọn database hoặc chia microservices sẽ dựa nhiều vào phỏng đoán.

Một requirement hữu ích có phạm vi và cách đo. “p95 latency dưới 300 ms cho API đọc trong giờ cao điểm” nói rõ loại request, percentile và hoàn cảnh. p95 nghĩa là ít nhất 95% giá trị đo nằm ở mức đó hoặc thấp hơn trong tập quan sát đã chọn; nó không phải thời gian trung bình. Bạn còn cần quyết định đo ở client hay server và có tính requests lỗi vào mẫu hay không.

Constraints là những giới hạn phải làm việc trong đó, chẳng hạn đội có hai người, ngân sách nhỏ hoặc đã có PostgreSQL. Assumptions là điều tạm coi đúng nhưng phải kiểm tra, ví dụ số devices tăng 10% mỗi tháng. Viết hai nhóm này ra giúp bạn biết quyết định nào phải xem lại khi tình hình thay đổi. Scope là phần làm trong giai đoạn này; nói rõ chưa có realtime sẽ tránh thiết kế một connection layer chưa cần đến.

## 3. Mental model

Hãy xem thiết kế như một câu trả lời cho đề bài. Mỗi component cần có một requirement giải thích vì sao nó xuất hiện. Nếu chưa chỉ ra được yêu cầu nào cần queue hoặc cache, hãy giữ phương án đơn giản làm mốc so sánh.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    latencyMS := []int{80, 95, 120, 180, 600}
    good := 0
    for _, ms := range latencyMS { if ms <= 300 { good++ } }
    fmt.Printf("%d/%d requests trong 300 ms\n", good, len(latencyMS))
}
// Output:
// 4/5 requests trong 300 ms
```

Ví dụ đếm tỷ lệ request đạt một threshold, chưa tính p95 từ mẫu lớn. Nó cho thấy một mục tiêu chỉ đo được khi bạn chọn rõ điều kiện đạt; hai khái niệm tỷ lệ đạt threshold và percentile không nên bị trộn lẫn.

## 5. Why & Trade-offs

Chốt requirements sớm giúp tránh làm thừa, nhưng không có nghĩa đóng băng chúng mãi. Nếu chỉ phục vụ một nhóm nội bộ, khả năng bảo trì và backup có thể đáng ưu tiên hơn multi-region. Khi requirements đổi, bạn cần sửa cả cách đánh giá thiết kế.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
