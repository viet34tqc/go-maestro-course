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

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Với peak 1.200 RPS, một instance đo được 400 RPS và chỉ muốn sử dụng 75% mức đó, cần ít nhất bao nhiêu replicas đang khỏe?
2. Implement `Replicas(peak, measuredCapacity int, utilization float64) (int,error)`. Peak không âm, capacity dương, utilization trong (0,1]. Dùng phép làm tròn lên; peak bằng 0 trả 0.
3. Muốn chịu được việc mất một replica ngay tại peak, bạn bổ sung điều kiện nào?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Capacity mục tiêu mỗi instance là 400 × 0,75 = 300 RPS. Cần ceil(1200/300) = 4 instances khỏe; để vẫn có 4 khi mất một, cần 5 trước khi sự cố xảy ra, giả sử tải phân phối đều và dependencies còn đủ capacity. Phép tính chưa tính thời gian autoscaling hoặc việc một vùng mất toàn bộ instances.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session084

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "fmt"
    "math"
)

func Replicas(peak, capacity int, utilization float64) (int,error) {
    if peak<0 || capacity<=0 || !(utilization>0 && utilization<=1) { return 0,fmt.Errorf("invalid capacity inputs") }
    return int(math.Ceil(float64(peak)/(float64(capacity)*utilization))),nil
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
n,err:=Replicas(1200,400,0.75); if err!=nil || n!=4 { t.Fatal(n,err) }
if _,err:=Replicas(10,0,0.75); err==nil { t.Fatal("capacity must be positive") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
