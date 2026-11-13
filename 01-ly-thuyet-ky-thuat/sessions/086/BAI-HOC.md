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

Mở [bài tập](BAI-TAP.md), tự giải thích lựa chọn rồi đối chiếu [lời giải](LOI-GIAI.md). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.
