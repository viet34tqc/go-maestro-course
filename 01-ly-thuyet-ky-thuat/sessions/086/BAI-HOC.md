# Session 086 — High-level architecture và tìm bottleneck

**Nhóm:** System design. Đọc sau [Session 085](../085/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Vẽ đường đi của request, phân biệt sequential với parallel work, và chọn điểm cần scale. Biết khi nào một modular monolith là lựa chọn đủ dùng.

## 2. Fundamental concepts

Một API aggregator lấy thông tin từ hai external providers rồi ghép thành response. Thiết kế tối thiểu có thể chỉ là một HTTP service với hai clients. Trước khi thêm gateway riêng, cache hoặc message broker, hãy ghi latency, capacity và failure behavior của từng bước trên đường request.

Nếu hai calls độc lập, chạy song song có thể giảm thời gian chờ từ tổng của chúng xuống gần thời gian nhánh chậm nhất, cộng overhead. Nhưng fan-out cũng làm tăng số upstream calls đang hoạt động. Hai requests phía người dùng có thể tạo bốn upstream calls; bạn cần concurrency limits và timeout budget để không đẩy quá tải sang provider.

Vertical scaling tăng resource cho một instance; horizontal scaling thêm instances. Stateless handlers dễ chia traffic hơn vì không giữ session bắt buộc trên đúng một process. Shared state vẫn nằm ở database, cache hoặc nơi khác và có thể thành bottleneck. Replication có thể tăng khả năng phục vụ reads nhưng kéo theo replication lag; partitioning chia dữ liệu thành các phần, còn sharding thường phân phối các phần đó qua nhiều nodes. Hot key có thể khiến một phần vẫn quá tải dù tổng capacity còn dư.

## 3. Mental model

Vẽ một request như một đường gồm các đoạn chờ và xử lý. Sau đó vẽ nhiều requests cùng đi qua để thấy nơi chúng tranh một resource. Điểm có nhiều tranh chấp nhất mới là ứng viên cần đo và cải thiện.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import ("fmt"; "time")
func main() {
    a,b:=80*time.Millisecond,120*time.Millisecond
    fmt.Println("sequential:",a+b)
    longest:=a; if b>longest { longest=b }
    fmt.Println("parallel lower-bound model:",longest)
}
// Output:
// sequential: 200ms
// parallel lower-bound model: 120ms
```

Đây là phép tính trên durations giả định, không phải benchmark của network thật. Parallel result chưa gồm connection setup, queue wait, serialization và scheduling; dùng nó để hiểu critical path, rồi đo trên implementation.

## 5. Why & Trade-offs

Modular monolith giúp ít thành phần vận hành và dễ dùng transaction trong một DB. Tách service hữu ích khi cần ownership, release hoặc capacity riêng, nhưng tạo thêm network boundaries và bài toán consistency. Chia theo tên folder chưa đủ lý do để chia process.

## Thực hành

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Vẽ aggregator có hai provider, nêu phần bắt buộc và optional trong response.
2. Implement `CriticalPath(branches []time.Duration, overhead time.Duration)(time.Duration,error)` cho các nhánh độc lập chạy song song. Trả max(branches)+overhead; durations âm là input sai; danh sách rỗng trả overhead.
3. Nếu thêm 10 replicas mà latency không giảm, bạn đo tiếp ở đâu?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Có thể để provider device inventory là bắt buộc, còn diagnostics optional. Khi diagnostics timeout, response phải ghi rõ thiếu diagnostics, tránh dùng zero value như thể đó là dữ liệu thật. Nếu API replicas chưa hết CPU mà latency tăng, kiểm tra pool wait, upstream latency, DB locks và limits phía provider; thêm replicas có thể làm contention nặng hơn.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session086

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "fmt"
    "time"
)

func CriticalPath(branches []time.Duration, overhead time.Duration)(time.Duration,error) {
    if overhead<0 { return 0,fmt.Errorf("negative overhead") }
    var longest time.Duration
    for _,d:=range branches { if d<0 { return 0,fmt.Errorf("negative duration") }; if d>longest { longest=d } }
    return longest+overhead,nil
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
d,err:=CriticalPath([]time.Duration{80*time.Millisecond,120*time.Millisecond},10*time.Millisecond)
if err!=nil || d!=130*time.Millisecond { t.Fatal(d,err) }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
