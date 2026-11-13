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

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Viết 3 functional requirements và 3 non-functional requirements cho API quản lý devices. Mỗi non-functional requirement phải có cách đo.
2. Implement `MeetsLatency(samples []int, thresholdMS int, requiredRatio float64) bool`: mẫu phải không rỗng, threshold không âm, ratio thuộc (0,1], mọi latency không âm. Trả true khi tỷ lệ mẫu không vượt threshold đạt requiredRatio; input sai trả false.
3. Vì sao kết quả tốt trên 5 requests chưa chứng minh API chịu được peak load?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Một bộ yêu cầu có thể là: tạo device, đổi tên và liệt kê theo tenant. Mục tiêu vận hành minh họa: 95% API đọc dưới 300 ms tại 500 RPS, không mất một write đã báo thành công khi process restart, và restore được bản backup trong 30 phút. Các con số là giả định cho bài học, cần được xác nhận với người dùng và vận hành.

Hàm bài tập chỉ kiểm tra một tập samples, không đo capacity. Năm requests có thể không tạo contention hoặc làm đầy pool; để chứng minh peak load cần workload đại diện, thời gian đo đủ dài và quan sát errors cùng resource usage.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session083

go 1.25.0
```

#### `solution.go`

```go
package solution

func MeetsLatency(samples []int, thresholdMS int, requiredRatio float64) bool {
    if len(samples)==0 || thresholdMS<0 || !(requiredRatio>0 && requiredRatio<=1) { return false }
    good:=0
    for _, ms:=range samples { if ms<0 { return false }; if ms<=thresholdMS { good++ } }
    return float64(good)/float64(len(samples)) >= requiredRatio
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
if !MeetsLatency([]int{100,200,400},300,0.6) { t.Fatal("expected pass") }
if MeetsLatency(nil,300,0.9) || MeetsLatency([]int{-1},300,0.9) { t.Fatal("invalid samples") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
