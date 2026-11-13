# Session 087 — Consistency, replication lag và concurrent writes

**Nhóm:** System design. Đọc sau [Session 086](../086/BAI-HOC.md). Các số liệu trong bài là giả định phục vụ học tập; không cần dựng infrastructure để đọc.

## 1. Learning objectives

Phân biệt stale reads với lost updates; hiểu consistency là một phần của API contract. Dùng version check để bảo vệ một lần cập nhật.

## 2. Fundamental concepts

Khi write vào primary rồi đọc từ replica chưa nhận write đó, client có thể thấy dữ liệu cũ. Eventual consistency cho phép sự chậm trễ này nếu hệ thống sẽ hội tụ dưới các giả định đã chọn. Read-after-write yêu cầu client thấy write của mình ở lần đọc sau; có thể cần đọc primary, session routing hoặc version-aware reads tùy hệ thống.

Lost update là vấn đề khác: hai callers cùng đọc version 3, rồi mỗi người ghi một tên khác. Nếu chỉ ghi theo ID, người ghi sau có thể đè kết quả trước mà không biết. Optimistic concurrency control yêu cầu write có điều kiện version vẫn bằng 3; một write thành công tăng version, write còn lại nhận conflict và phải quyết định lại.

CAP nói về lựa chọn giữa consistency theo nghĩa linearizability và availability theo định nghĩa của mô hình khi network partition xảy ra. Nó không phải quy tắc “luôn chọn tùy ý hai trong ba” cho mọi thời điểm. Với dữ liệu thanh toán, bạn có thể từ chối ghi ở phía không đủ quyền quyết định; với một số dữ liệu hiển thị, chấp nhận stale reads có thể hợp lý hơn. Mỗi loại operation cần requirement riêng.

## 3. Mental model

Mỗi response là một lời hứa về phiên bản dữ liệu caller được thấy. Hãy tách câu hỏi “tôi đọc mới tới đâu?” khỏi câu hỏi “write của tôi có đè lên thay đổi chưa biết không?”.

## 4. Worked examples

Chương trình Go nhỏ dưới đây cô lập một phần cơ chế để bạn nhìn được input và output. Nó không mô phỏng đầy đủ một distributed system.

```go
package main
import "fmt"
func main() {
    version:=3
    expectedA,expectedB:=3,3
    if version==expectedA { version++ }
    fmt.Println("B can write:",version==expectedB)
    fmt.Println("current version:",version)
}
// Output:
// B can write: false
// current version: 4
```

B bị từ chối vì A đã thay đổi version. Trong database, kiểm tra và cập nhật phải cùng một conditional statement hoặc cơ chế transaction phù hợp; kiểm tra ở Go rồi UPDATE vô điều kiện vẫn có race.

## 5. Why & Trade-offs

Stronger consistency thường cần thêm coordination, có thể tăng latency hoặc giảm khả năng phục vụ khi mất liên lạc. Eventual consistency đòi hỏi UI và workflow chấp nhận dữ liệu cũ, cùng cơ chế xử lý conflicts. Không có lựa chọn tốt nhất cho mọi dữ liệu.

## Thực hành

Mở [bài tập](BAI-HOC.md#exercises), tự giải thích lựa chọn rồi đối chiếu [lời giải](BAI-HOC.md#solutions). Với câu hỏi thiết kế, đáp án là một phương án có giả định rõ ràng; phương án khác vẫn có thể đúng nếu đáp ứng requirements.

<a id="exercises"></a>

## 6. Exercises

1. Mô tả một tình huống stale read và một tình huống lost update; không dùng chung một lời giải cho cả hai.
2. Implement pure function `Rename(current Record, expected int, name string)(Record,bool)`. Record có Name string, Version int. Chỉ đổi tên và tăng version khi expected khớp và name không rỗng; sai điều kiện trả nguyên record,false.
3. Nếu request bị conflict, có nên tự lấy version mới rồi ghi đè không?

### Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án

Stale read có thể xuất hiện khi client đọc replica ngay sau khi write primary; lost update xuất hiện khi hai writers cùng dựa trên state cũ. Tự lấy version mới rồi ghi đè sẽ bỏ qua lý do dùng version check: có thể xóa quyết định của người khác. Caller cần đọc lại, merge theo nghiệp vụ hoặc để người dùng xác nhận.

### Code lời giải đầy đủ

#### `go.mod`

```text
module example.com/study/session087

go 1.25.0
```

#### `solution.go`

```go
package solution

type Record struct { Name string; Version int }
func Rename(current Record, expected int, name string)(Record,bool) {
    if current.Version!=expected || name=="" { return current,false }
    current.Name=name; current.Version++; return current,true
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
original:=Record{"old",3}; updated,ok:=Rename(original,3,"new")
if !ok || updated.Version!=4 || original.Name!="old" { t.Fatal(updated,ok) }
if got,ok:=Rename(updated,3,"stale"); ok || got!=updated { t.Fatal(got,ok) }
}
```

### Đọc và chạy thử

Đọc assertions để biết mỗi input cần cho kết quả gì. Nếu muốn chạy, tự lưu ba khối trên theo đúng tên trong một thư mục trống rồi chạy `go test ./...`. Đây là test cho hàm nhỏ trong bài, không phải load test hay bằng chứng hệ thống đã đạt SLO.

<!-- END SOLUTIONS -->

</details>
