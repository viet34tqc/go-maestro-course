# Session 027 — Package boundaries và import direction

**Nhóm:** Backend thường dùng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Label` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi một chương trình còn nhỏ, đặt mọi thứ trong package main giúp viết nhanh. Nhưng nếu phần xử lý dữ liệu bắt đầu dùng cả kiểu HTTP, sau này đổi cách nhận request cũng có thể buộc ta sửa quy tắc dữ liệu. Chia package theo trách nhiệm giúp giảm mối liên hệ đó: handler lo giao tiếp, còn domain giữ các quy tắc của bài toán.

Package là nhóm tệp Go được biên dịch cùng nhau; module là tập package có chung go.mod. Trong ví dụ đầu, hàm label chỉ nhận một chuỗi và trả một chuỗi. Cách viết này giúp quan sát bước xử lý tên mà không cần dựng HTTP server.

## 3. Mental model

Package là ranh giới trách nhiệm và phụ thuộc. Vẽ mũi tên import để thấy phần nào biết phần nào; khi có vòng import, hãy xem lại nơi đặt quyết định thay vì chỉ chuyển code vào util.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func label(raw string) string {
	return "device:" + strings.TrimSpace(raw)
}
func main() {
	fmt.Println(label(" edge-1 "))
}

// Output:
// device:edge-1
```

Hàm `label` dùng `strings.TrimSpace(raw)` để bỏ khoảng trắng ở đầu và cuối tên. Sau đó nó ghép tiền tố `device:` vào chuỗi đã làm sạch. Khi main truyền `" edge-1 "`, khoảng trắng ngoài bị bỏ đi nên kết quả là `device:edge-1`.

Ví dụ này mới minh họa cách biến đổi chuỗi; nó chưa kiểm tra tên có rỗng sau khi trim hay không. Trong bài tập, bước kiểm tra đó thuộc hàm tạo `domain.NewName`. Nhờ dùng hàm tạo, Label không phải tự chép lại quy tắc tên hợp lệ ở nhiều nơi.

Ví dụ thứ hai: Nếu handler import domain, domain không thể import ngược handler để lấy mã HTTP, vì Go sẽ phát hiện import cycle. Hãy để domain trả lỗi dữ liệu còn handler chọn mã phản hồi. Thư mục internal thêm giới hạn import theo cây thư mục, nhưng không phải cơ chế kiểm tra quyền người dùng lúc chạy.

## 5. Why & Trade-offs

Chia package hữu ích khi phần quy tắc dữ liệu cần được dùng từ nhiều kiểu handler. Tuy vậy, không cần tách mỗi struct thành một package riêng; nên tách theo trách nhiệm để hướng import dễ hiểu. Hàm tạo NewName giúp tập trung kiểm tra, nhưng kiểu chuỗi có tên vẫn có thể bị ép kiểu trực tiếp, nên nó không tạo ra sự đóng kín tuyệt đối.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/code)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
