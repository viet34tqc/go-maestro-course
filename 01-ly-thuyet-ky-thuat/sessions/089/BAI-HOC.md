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

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Chọn policy khi diagnostics lỗi nhưng inventory còn khỏe.
2. Implement `FitsBudget(budget,attempt,backoff,reserve time.Duration, attempts int) bool`: attempts phải dương; durations không âm; tổng attempts*attempt+(attempts-1)*backoff+reserve không vượt budget. Bài chỉ dùng giá trị nhỏ đủ tránh overflow.
3. Vì sao HTTP timeout sau POST không chứng minh thao tác chưa được thực hiện?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Có thể trả inventory và đánh dấu diagnostics unavailable nếu diagnostics optional. POST có thể đã được upstream commit trước khi response mất trên mạng; retry mù có thể tạo tác động lần hai. Cần idempotency key hoặc operation status có identity ổn định. Budget planner không thay context và không tự thực hiện retry policy.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session089

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "time"
)

func FitsBudget(budget,attempt,backoff,reserve time.Duration, attempts int) bool {
    if attempts<=0 || budget<0 || attempt<0 || backoff<0 || reserve<0 { return false }
    return time.Duration(attempts)*attempt+time.Duration(attempts-1)*backoff+reserve<=budget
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
if !FitsBudget(time.Second,300*time.Millisecond,100*time.Millisecond,150*time.Millisecond,2) { t.Fatal("850ms fits") }
if FitsBudget(time.Second,800*time.Millisecond,0,0,2) { t.Fatal("1600ms exceeds") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
