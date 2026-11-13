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

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Định nghĩa SLI cho API aggregator có diagnostics optional: response thiếu diagnostics có bị coi là lỗi không?
2. Implement `RemainingBudget(total,failed,allowedFailures int)(int,error)`. Các counts không âm, failed và allowedFailures không vượt total. Kết quả có thể âm khi đã vượt budget.
3. Nêu một workload có thể khiến benchmark cache-hit đẹp nhưng production vẫn chậm.

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

SLI phải theo contract: có thể tách availability của dữ liệu bắt buộc khỏi completeness của diagnostics, thay vì gom thành một số che mất vấn đề. Benchmark chỉ đọc một hot key sẽ không thấy miss storm, upstream fan-out hoặc DB query mới; cần workload theo phân bố keys và miss rate thực tế. Budget âm cần giữ lại để thấy mức vi phạm, không tự ép về 0.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session091

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "fmt"
)

func RemainingBudget(total,failed,allowed int)(int,error) {
    if total<0 || failed<0 || allowed<0 || failed>total || allowed>total { return 0,fmt.Errorf("invalid counts") }
    return allowed-failed,nil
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
n,err:=RemainingBudget(1000,5,1); if err!=nil || n!=-4 { t.Fatal(n,err) }
if _,err:=RemainingBudget(10,11,1); err==nil { t.Fatal("invalid count") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
