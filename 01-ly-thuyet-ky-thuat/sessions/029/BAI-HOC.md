# Session 029 — Typed configuration và startup validation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 028](../028/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Load` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Biến môi trường cung cấp dữ liệu dưới dạng chuỗi, trong khi chương trình cần những giá trị như số cổng và thời gian chờ. Parse là bước đổi chuỗi sang kiểu Go; validation là bước xem giá trị vừa đọc có phù hợp với yêu cầu hay không. Hai bước này cần tách rõ, vì số 0 đọc được thành int nhưng vẫn không phải cổng hợp lệ của bài.

Ví dụ đầu kiểm tra cả lỗi đổi kiểu lẫn khoảng cho phép. Hãy so sánh 8080 với 0 để thấy vì sao chỉ gọi strconv.Atoi là chưa đủ.

## 3. Mental model

Configuration đi qua ba bước: đọc dữ liệu, đổi sang type cần dùng, rồi kiểm tra ý nghĩa. Biến môi trường có tồn tại không chưa đủ; giá trị ấy còn phải phù hợp với cách service sẽ chạy.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strconv"
)

func validPort(raw string) bool {
	port, err := strconv.Atoi(raw)
	return err == nil && port >= 1 && port <= 65535
}
func main() {
	fmt.Println(validPort("8080"))
	fmt.Println(validPort("0"))
}

// Output:
// true
// false
```

strconv.Atoi nhận raw và trả về port cùng err. Biểu thức trong validPort chỉ cho kết quả true khi không có lỗi và port nằm trong khoảng 1 đến 65535. Vì thế 8080 được chấp nhận, còn 0 bị từ chối dù Atoi vẫn đọc được nó.

Cách ghép điều kiện này phù hợp khi chỉ cần biết hợp lệ hay không. Trong Load của bài tập, bạn còn cần trả lỗi để bên gọi biết cấu hình không dùng được, thay vì âm thầm thay một giá trị sai bằng mặc định.

Ví dụ thứ hai: Nếu PORT không có trong map, Load giữ 8080; nếu PORT có nhưng giá trị rỗng, hàm trả lỗi để người vận hành biết cấu hình chưa hoàn chỉnh. Tương tự, time.ParseDuration đọc được 2s nhưng không đọc 2 thành hai giây, vì chuỗi sau thiếu đơn vị.

## 5. Why & Trade-offs

Kiểm tra cấu hình lúc khởi động giúp lỗi được phát hiện trước khi service nhận request. Đừng dùng mặc định để che một giá trị đã được khai báo sai, vì người vận hành sẽ khó nhận ra cấu hình không có tác dụng. Khi log cấu hình, chọn rõ các trường an toàn thay vì in nguyên object có thể chứa password hoặc token.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/time#ParseDuration)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
