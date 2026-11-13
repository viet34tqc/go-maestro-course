# Session 088 — Async jobs, delivery guarantees và outbox

**Nhóm:** System design. Đọc sau [Session 087](../087/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Thiết kế request nhận job, theo dõi trạng thái và xử lý duplicate delivery. Hiểu vì sao queue không tự bảo đảm side effect chỉ xảy ra một lần.

## 2. Fundamental concepts

Giả sử việc xuất báo cáo mất một phút. Giữ HTTP request mở suốt thời gian đó có thể không phù hợp; API có thể tạo job và trả job ID, rồi worker xử lý sau. Accepted chỉ nói hệ thống đã nhận công việc theo contract, không có nghĩa báo cáo đã hoàn thành. Caller cần nơi đọc trạng thái queued, running, succeeded hoặc failed.

Với at-least-once delivery, một message có thể được gửi lại, chẳng hạn worker đã ghi kết quả nhưng mất kết nối trước khi ACK. Consumer cần idempotency dựa trên identity ổn định của event hoặc business operation. Chỉ nhớ ID trong RAM sẽ mất sau restart; ghi dedup record trước side effect cũng có thể làm mất việc nếu crash ở giữa. Cần thiết kế transaction hoặc dùng idempotency contract của nơi thực hiện side effect.

Transactional outbox giải quyết việc business write và ý định publish phải được lưu cùng transaction. Publisher đọc outbox và có thể publish trùng; consumer vẫn cần xử lý duplicates. Ordering cũng phải có phạm vi: thứ tự theo một account hoặc aggregate thường thực tế hơn thứ tự toàn cục. Nếu workflow qua nhiều services, saga có thể dùng các bước bù, nhưng compensation là hành vi nghiệp vụ chứ không phải rollback xuyên mạng tự động.

## 3. Mental model

Đi theo các mốc crash: trước commit, sau commit, sau gửi message, sau side effect và trước ACK. Ở mỗi mốc, hỏi retry có làm mất việc hoặc làm lại một tác động không.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    seen:=map[string]bool{}
    applied:=0
    for _, id:=range []string{"e1","e1","e2"} {
        if seen[id] { continue }
        seen[id]=true
        applied++
    }
    fmt.Println(applied)
}
// Output:
// 2
```

Ví dụ chạy tuần tự trong một process để minh họa dedup. Nó không có durable storage, transaction hoặc external side effect, vì vậy không chứng minh exactly-once execution trong production.

## 5. Why & Trade-offs

Async jobs giúp request phản hồi sớm và hấp thụ burst có giới hạn, đổi lại có queue delay, job state và recovery. Nếu thao tác nhanh và caller cần kết quả ngay, synchronous call thường đơn giản hơn. Một queue không giới hạn chỉ trì hoãn việc hệ thống thừa nhận quá tải.

## Thực hành

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Vẽ API tạo job và API đọc kết quả; nêu behavior khi client retry tạo job.
2. Implement `UniqueEvents(ids []string) []string`: giữ lần đầu của từng ID theo đúng thứ tự input, bỏ ID rỗng. Đây là pure function mô phỏng dedup, không được mô tả là consumer durable.
3. Publisher gửi thành công rồi crash trước khi đánh dấu outbox đã gửi. Chuyện gì xảy ra khi restart?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

API có thể nhận POST /report-jobs với idempotency key, trả job ID; GET /report-jobs/{id} trả state và link kết quả khi sẵn sàng. Idempotency key phải có scope tenant và cần kiểm tra payload tương ứng. Publisher crash ở mốc đã gửi nhưng chưa đánh dấu có thể gửi lại cùng event; consumer phải chịu được duplicate. Việc ghi “đã gửi” trước khi publish lại có nguy cơ mất message khi crash.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session088

go 1.25.0
```

#### `solution.go`

```go
package solution

func UniqueEvents(ids []string) []string {
    seen:=map[string]bool{}; out:=[]string{}
    for _,id:=range ids { if id=="" || seen[id] { continue }; seen[id]=true; out=append(out,id) }
    return out
}
```

### Tests

#### `solution_test.go`

```go
package solution
import (
    "testing"
    "strings"
)
func TestSolution(t *testing.T) {
got:=UniqueEvents([]string{"e2","e1","e2","","e3"})
if strings.Join(got,",")!="e2,e1,e3" { t.Fatal(got) }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
