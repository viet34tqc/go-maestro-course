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

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Vì sao replica không thay thế backup khi người dùng xóa nhầm toàn bộ dữ liệu?
2. Implement `LossWindow(lastRecoveryPoint,incident time.Time)(time.Duration,error)`: từ chối incident trước recovery point; bằng nhau trả 0.
3. Viết checklist restore drill gồm ít nhất 5 bước và cách xác nhận dữ liệu đúng.

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Replication có thể sao chép luôn lệnh xóa nên không giữ một điểm quá khứ để quay lại. Drill có thể gồm chọn recovery point, dựng môi trường cô lập, khôi phục dữ liệu và logs cần thiết, kiểm tra record counts/constraints cùng truy vấn nghiệp vụ, rồi đo tổng thời gian và ghi lại các bước còn phụ thuộc thủ công. Không mở traffic trước khi xác minh quyền truy cập và tính đúng của dữ liệu.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session090

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "fmt"
    "time"
)

func LossWindow(last,incident time.Time)(time.Duration,error) {
    if incident.Before(last) { return 0,fmt.Errorf("incident precedes recovery point") }
    return incident.Sub(last),nil
}
```

### Tests

#### `solution_test.go`

```go
package solution
import (
    "testing"
    "time"
)
func TestSolution(t *testing.T) {
now:=time.Unix(0,0); d,err:=LossWindow(now,now.Add(20*time.Minute))
if err!=nil || d!=20*time.Minute { t.Fatal(d,err) }
if _,err:=LossWindow(now,now.Add(-time.Second)); err==nil { t.Fatal("invalid chronology") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
