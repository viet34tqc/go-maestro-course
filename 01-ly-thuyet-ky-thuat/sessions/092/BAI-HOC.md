# Session 092 — Case study: multi-tenant platform và cách phát triển thiết kế

**Nhóm:** System design. Đọc sau [Session 091](../091/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Tổng hợp requirements, estimates, API/data model, architecture, failure modes và trade-offs. Chỉ thêm components khi có bằng chứng hoặc requirement cần chúng.

## 2. Fundamental concepts

Đề bài: xây nền tảng quản lý devices cho nhiều khách hàng. Nhóm đầu tiên có 100 tenants, peak 500 RPS, đọc nhiều hơn ghi, hai external providers và diagnostics optional. API đọc cần p95 dưới 400 ms trong workload đã định; writes phải có tenant isolation và retry không tạo bản ghi trùng. Những con số này là input giả định của case study, không mô tả một sản phẩm thật.

Thiết kế ban đầu có thể là một modular Go service, PostgreSQL và hai HTTP clients có bounded concurrency. Principal đã xác minh cung cấp tenant; mọi query, cache key và job lookup đều giữ scope đó. Dùng unique constraints và conditional updates cho writes, idempotency record cho thao tác cần replay. Chưa thêm cache nếu measurements chưa chỉ ra upstream latency hoặc read load cần nó; chưa thêm broker nếu chưa có công việc cần tách khỏi request.

Khi xuất báo cáo dài hơn request budget, thêm job table và worker; nếu cần publish event sau write, xem xét outbox cùng transaction. Khi upstream reads lặp nhiều, thêm cache với TTL theo độ cũ chấp nhận được và coalescing có deadline. Khi một nhóm chức năng cần capacity hoặc release độc lập, đánh giá tách service cùng chi phí vận hành, consistency và on-call. Quyết định phải đi kèm tín hiệu để xem lại, chẳng hạn pool wait tăng hoặc upstream quota thường xuyên hết.

Security và cost đi xuyên suốt thiết kế. Cô lập tenant phải được test ở DB, cache và realtime subscriptions; logs tránh secrets. Ước lượng chi phí storage, network egress, observability và số components phải vận hành, không chỉ tiền CPU. Ghi một decision record ngắn: vấn đề, lựa chọn, phương án khác, lý do, rủi ro và dấu hiệu cần thay đổi.

## 3. Mental model

Hãy kể lại một request bình thường, một request retry và một dependency outage. Nếu không giải thích được dữ liệu đi đâu, ai giữ state và failure được biểu diễn ra sao trong cả ba câu chuyện, sơ đồ vẫn còn thiếu.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    needsLongJob:=true
    measuredReadPressure:=false
    components:=[]string{"HTTP service","PostgreSQL"}
    if needsLongJob { components=append(components,"job worker") }
    if measuredReadPressure { components=append(components,"read cache") }
    fmt.Println(components)
}
// Output:
// [HTTP service PostgreSQL job worker]
```

Ví dụ minh họa việc thêm component vì nhu cầu cụ thể, không phải algorithm tự chọn architecture. Worker có thể cùng binary ở mode khác; có job không đồng nghĩa bắt buộc phải có broker hoặc microservice riêng.

## 5. Why & Trade-offs

Phương án ít components giảm số failure boundaries và chi phí vận hành nhưng có thể phải scale chung nhiều chức năng. Phương án tách nhiều services cho phép độc lập hơn nhưng cần contracts, tracing, deployment và coordination tốt hơn. Hãy so cả chi phí đội ngũ, không chỉ throughput lý thuyết.

## Thực hành

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Viết bản thiết kế 1–2 trang cho case study, gồm requirements, estimates, API, schema, sơ đồ và ba failure scenarios.
2. Implement `ScopedCacheKey(tenant,resource string)(string,error)` dùng JSON array hai strings để tránh nối key nhập nhằng. Từ chối chuỗi rỗng; khác tenant phải ra key khác.
3. Nêu ba điều kiện đo được khiến bạn thay đổi thiết kế. Chọn một thay đổi và viết decision record, bao gồm cách rollout và rollback.

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Một đáp án hợp lý bắt đầu với GET /devices và POST /report-jobs; DB có devices, jobs và idempotency records đều mang tenant scope. Sơ đồ là client → identity boundary → HTTP service → DB/providers, với worker đọc jobs. Failure scenarios gồm provider diagnostics timeout, DB unavailable và client retry sau khi write đã commit. Policy có thể là partial response cho diagnostics, fail rõ cho dữ liệu bắt buộc, và replay kết quả idempotent cho retry đúng payload.

Tín hiệu đổi thiết kế có thể là p95 upstream vượt budget, pool wait chiếm phần lớn latency hoặc số jobs tồn đọng vượt mục tiêu completion time trong nhiều cửa sổ. Đừng chỉ viết “khi hệ thống lớn”: cần threshold đã chọn cùng cách đo. Rollout cache nên bắt đầu với scope nhỏ, theo dõi hit/miss và correctness; rollback phải có khả năng bypass cache mà không làm vượt quota upstream.

Hàm key dưới đây chỉ tạo identity không nhập nhằng; không thực hiện authentication hay authorization. Cả tenant và resource vẫn phải được kiểm tra quyền trước khi lấy dữ liệu.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session092

go 1.25.0
```

#### `solution.go`

```go
package solution
import (
    "fmt"
    "encoding/json"
)

func ScopedCacheKey(tenant,resource string)(string,error) {
    if tenant=="" || resource=="" { return "",fmt.Errorf("tenant and resource required") }
    value,err:=json.Marshal([2]string{tenant,resource}); return string(value),err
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
a,_:=ScopedCacheKey("a:b","c"); b,_:=ScopedCacheKey("a","b:c")
if a==b { t.Fatal("ambiguous key") }
if _,err:=ScopedCacheKey("","r1"); err==nil { t.Fatal("tenant required") }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
