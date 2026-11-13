# Session 050 — Benchmarking, profiling và fuzzing

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 049](../049/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Normalize` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Trước khi tối ưu một hàm, cần biết nó đang cho kết quả đúng và có thực sự chiếm nhiều thời gian hay không. Benchmark đo chi phí của một tác vụ lặp lại; profile giúp tìm nơi chương trình dành thời gian hoặc bộ nhớ. Fuzzing tạo nhiều đầu vào để thử những trường hợp ta chưa nghĩ tới.

Ví dụ đầu chuẩn hóa một chuỗi tên bằng cách bỏ khoảng trắng ngoài và đổi chữ thường. Nó còn kiểm tra một tính chất: áp dụng cùng phép chuẩn hóa lần nữa không làm thay đổi kết quả.

## 3. Mental model

Benchmark đo một workload cụ thể, còn profile cho biết chi phí tập trung ở đâu. Hãy đo trước khi tối ưu và kiểm tra workload có giống tình huống bạn muốn cải thiện không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
func main() {
	value := normalize("  ĐIỆN Thoại  ")
	fmt.Println(value)
	fmt.Println(normalize(value) == value)
}

// Output:
// điện thoại
// true
```

strings.TrimSpace bỏ khoảng trắng Unicode ở hai đầu, rồi strings.ToLower đổi chữ hoa thành chữ thường. Vì vậy đầu vào có ĐIỆN Thoại và khoảng trắng ngoài cho kết quả điện thoại, trong khi dấu cách giữa hai từ được giữ. Dòng so sánh tiếp theo in true vì value đã ở dạng mà normalize tạo ra.

Tính chất làm hai lần không đổi rất hữu ích cho fuzz, nhưng nó chưa đủ chứng minh hàm đúng. Một hàm luôn trả rỗng cũng thỏa tính chất đó. Vì vậy cần kết hợp các ví dụ có kết quả mong đợi cụ thể với test tính chất.

Ví dụ thứ hai: Một hàm luôn trả chuỗi rỗng vẫn thỏa tính chất làm hai lần không đổi. Test cụ thể như Normalize(" Go ") phải ra go sẽ phát hiện ngay việc mất dữ liệu đó. Unicode lowercasing cũng không có nghĩa hàm đã thực hiện chuẩn hóa NFC hoặc xử lý chữ theo mọi locale.

## 5. Why & Trade-offs

Chỉ tối ưu sau khi có test bảo vệ kết quả và profile cho thấy phần mã đáng quan tâm. Benchmark cục bộ không thay load test và không tự trở thành cam kết thời gian phản hồi. Hãy giữ workload đo cố định, quan sát cấp phát và tránh đặt ngưỡng tốc độ khiến test thất bại chỉ vì tải máy thay đổi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/security/fuzz/)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
