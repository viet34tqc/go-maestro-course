# Session 048 — Debugging, slog và diagnostic workflow

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 038](../038/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `IncidentSummary` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi điều tra request chậm, cần chọn công cụ theo câu hỏi đang hỏi. slog tạo log có cấu trúc; Delve cho phép dừng để xem biến; coverage cho biết dòng mã nào đã chạy qua; race detector tìm truy cập bộ nhớ thiếu đồng bộ. Profile lại giúp xem thời gian hoặc tài nguyên đang tập trung ở đâu.

Lab xử lý log ngoại tuyến, nghĩa là đọc dữ liệu đã có thay vì theo dõi service đang chạy. Ví dụ đầu dùng Scanner để đếm dòng ERROR và nhắc rằng việc đọc từng dòng cũng có thể thất bại.

## 3. Mental model

Debugging bắt đầu bằng một giả thuyết có thể bị bác bỏ. Log và debugger giúp nhìn state ở những điểm quyết định; thêm càng nhiều log chưa chắc làm bằng chứng rõ hơn.

## 4. Worked examples

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(strings.NewReader("INFO\nERROR\n"))
	count := 0
	for scanner.Scan() {
		if scanner.Text() == "ERROR" {
			count++
		}
	}
	fmt.Println(count, scanner.Err())
}

// Output:
// 1 <nil>
```

Scanner đọc lần lượt INFO rồi ERROR từ reader. Chỉ dòng có nội dung ERROR làm count tăng, nên kết quả đếm là 1. Sau vòng lặp, scanner.Err trả nil vì reader kết thúc bình thường, tạo dòng 1 <nil>.

Scan trả false không chỉ khi hết dữ liệu mà còn khi có lỗi đọc hoặc dòng quá dài. Vì vậy bước xét Err là một phần bắt buộc để biết kết quả đã đầy đủ. Lab áp dụng nguyên tắc này rồi decode từng dòng JSON để đếm request, lỗi và thời gian lớn nhất.

Ví dụ thứ hai: Hai log có duration_ms lần lượt 12 và 45 cho MaxMillis bằng 45, không phải 57. Mỗi bản ghi hợp lệ tăng Requests theo schema của lab; một dòng log hệ thống bất kỳ không tự có nghĩa là một request. Cần kiểm tra định dạng nguồn trước khi áp dụng bộ phân tích cho dữ liệu khác.

## 5. Why & Trade-offs

Khi đọc stream, luôn xem lỗi kết thúc trước khi coi số liệu tổng hợp là đầy đủ. Không đưa nguyên log vào lỗi công khai vì nó có thể chứa token hoặc dữ liệu riêng tư. Nếu request đang chờ DB, hãy quan sát chờ đợi và kết nối thay vì chỉ tìm một hàm tốn CPU.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/doc/diagnostics)
- [Tài liệu chính thức 2](https://go.dev/doc/articles/race_detector)
- [Tài liệu chính thức 3](https://pkg.go.dev/log/slog)
- [Tài liệu chính thức 4](https://github.com/go-delve/delve/tree/master/Documentation)
