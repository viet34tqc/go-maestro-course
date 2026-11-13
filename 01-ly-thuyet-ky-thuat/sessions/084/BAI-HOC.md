# Session 084 — Capacity estimation: tính tải trước khi chọn giải pháp

**Nhóm:** System design. Đọc sau [Session 083](../083/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Ước lượng RPS, concurrent work, storage và bandwidth. Dùng số đo của một instance để tính mốc replicas ban đầu và nhận ra giới hạn của phép tính.

## 2. Fundamental concepts

Một triệu requests mỗi ngày không có nghĩa hệ thống luôn nhận một tốc độ cố định. Average RPS là số requests chia số giây quan sát; peak RPS là tải cao ở một khoảng cụ thể. Nếu người dùng tập trung vào đầu giờ làm việc, thiết kế chỉ theo average có thể thiếu capacity đúng lúc cần nhất.

Với hệ thống ở trạng thái ổn định, Little’s Law liên hệ số công việc trung bình đang ở trong hệ thống L, tốc độ công việc hoàn thành λ và thời gian ở trong hệ thống W: L = λ × W. Ví dụ 500 requests/giây với thời gian trung bình 0,2 giây tương ứng khoảng 100 requests đang xử lý hoặc chờ. Đây là quan hệ về các giá trị trung bình trong cùng boundary, không phải công thức lấy RPS nhân p99 để dự đoán chắc peak concurrency.

Storage estimation cần tính records mới, kích thước mỗi record, retention, indexes và replication. Bandwidth cần cả chiều request lẫn response. Với replicas, lấy peak load chia capacity đo được của một instance là điểm khởi đầu; cần chừa headroom và tính trường hợp mất một instance. Database hoặc upstream dùng chung có thể trở thành bottleneck trước khi CPU của API đầy.

## 3. Mental model

Hãy thống nhất đơn vị trước khi bấm máy: requests/giây, giây/request, bytes/record. Sau đó ghi mỗi giả định cạnh kết quả để biết con số nào sẽ đổi khi workload đổi.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    rps, seconds := 500.0, 0.2
    fmt.Printf("average concurrent work: %.0f\n", rps*seconds)
    dailyBytes := int64(100000)*1024
    fmt.Println("30-day raw bytes:", dailyBytes*30)
}
// Output:
// average concurrent work: 100
// 30-day raw bytes: 3072000000
```

Kết quả storage mới là raw data cho 100.000 records/ngày, mỗi record 1 KiB. Chưa có indexes, backups hoặc replication; hãy ghi rõ phần thiếu thay vì coi con số này là dung lượng disk cuối cùng.

## 5. Why & Trade-offs

Ước lượng giúp loại phương án không phù hợp mà chưa cần dựng cả hệ thống. Tuy nhiên, scale tuyến tính chỉ là giả định: thêm API replicas không tự tăng capacity của một DB. Sau khi tính, phải load test để kiểm tra giả định.

## Thực hành

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
