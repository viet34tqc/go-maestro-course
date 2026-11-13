# Session 030 — Error contracts và HTTP mapping

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 029](../029/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Status` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một lỗi thường đi qua nhiều tầng trước khi tới handler. Mỗi tầng muốn thêm thông tin như tên thiết bị hoặc thao tác đang làm, nhưng bên gọi vẫn cần biết nguyên nhân gốc. Go hỗ trợ việc này bằng cách bọc lỗi với %w và kiểm tra bằng errors.Is.

Trong ví dụ đầu, cả hai chuỗi lỗi đều nhắc tới missing. Điểm khác nhau nằm ở việc lỗi gốc có còn được giữ trong chuỗi lỗi hay chỉ được chép thành văn bản.

## 3. Mental model

Một lỗi có thể giữ nguyên ý nghĩa khi đi qua nhiều layers nhưng đổi cách trình bày ở boundary. Domain nói việc gì thất bại, HTTP layer chọn status và response phù hợp cho client.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	missing := errors.New("missing")
	wrapped := fmt.Errorf("device a1: %w", missing)
	textOnly := fmt.Errorf("device a1: %v", missing)
	fmt.Println(errors.Is(wrapped, missing))
	fmt.Println(errors.Is(textOnly, missing))
}

// Output:
// true
// false
```

Biến missing là một giá trị lỗi cụ thể do errors.New tạo ra. Dòng tạo wrapped dùng %w nên giữ liên kết với giá trị đó; errors.Is tìm theo liên kết và trả true. Dòng tạo textOnly dùng %v nên chỉ đưa nội dung lỗi vào chuỗi, khiến phép kiểm tra thứ hai trả false.

Vì vậy, nội dung nhìn giống nhau chưa đủ để hai lỗi có cùng ý nghĩa đối với chương trình. Hàm Status của bài tập cần phân loại theo errors.Is, để lỗi vẫn được nhận ra sau khi tầng dưới thêm thông tin.

Ví dụ thứ hai: errors.New("missing") tạo một lỗi mới chứ không tự trở thành ErrMissing. Với errors.Join chứa cả ErrMissing và ErrConflict, errors.Is có thể nhận ra cả hai; Status phải xét theo thứ tự đã hứa, nên trường hợp đó trả 404.

## 5. Why & Trade-offs

Việc phân loại lỗi nên diễn ra ở tầng trả phản hồi HTTP hoặc gRPC. Các tầng bên trong giữ nguyên nguyên nhân bằng %w, còn handler quyết định mã công khai phù hợp. Không nên gửi nguyên lỗi nội bộ cho client, vì thông tin phục vụ debug có thể không phù hợp để công bố.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/blog/go1.13-errors)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
