# Session 028 — Dependency injection và composition root

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Build` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Giả sử handler cần tra tên thiết bị từ một dịch vụ bên ngoài. Nếu handler tự đọc biến môi trường và tự mở client, test cũng phải chuẩn bị môi trường đó. Việc truyền hàm lookup từ ngoài vào giúp handler chỉ tập trung vào cách nhận yêu cầu và trả kết quả.

Dependency injection là cách cung cấp thành phần phụ thuộc cho nơi cần dùng nó. Nơi đầu chương trình tạo client rồi ghép vào handler thường được gọi là composition root. Ví dụ dưới dùng một hàm lookup đơn giản để thấy rõ cách ghép hai phần này.

## 3. Mental model

Composition root là nơi lắp các bộ phận trước khi service chạy. Business code nhận dependency đã chuẩn bị sẵn, giống nhận dụng cụ cần dùng, thay vì tự tìm cấu hình và tự tạo mọi thứ giữa một request.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Lookup func(string) string

func build(lookup Lookup) func(string) string {
	return func(id string) string { return lookup(id) }
}
func main() {
	handler := build(func(id string) string { return "device:" + id })
	fmt.Println(handler("a1"))
}

// Output:
// device:a1
```

Kiểu Lookup mô tả một hàm nhận ID và trả chuỗi. Hàm build nhận lookup rồi trả một hàm khác; hàm được trả về vẫn dùng đúng lookup đã truyền vào. Trong main, lookup giả ghép device: với ID, nên gọi handler với a1 sẽ in device:a1.

Điều cần chú ý là build không tự quyết định lookup đọc từ mạng hay từ dữ liệu trong bộ nhớ. Khi viết test, bạn có thể thay lookup bằng hàm ghi lại ID và số lần được gọi. Khi chạy thật, nơi khởi tạo truyền một hàm gọi client vào cùng vị trí đó.

Ví dụ thứ hai: Một lookup giả có thể ghi lại id nhận được và tăng bộ đếm mỗi lần chạy. Sau khi gửi request với id=a1, test kiểm tra cả giá trị a1 lẫn số lần gọi bằng 1. Nếu lookup trả lỗi có thông tin bí mật, handler vẫn phải trả thông báo công khai cố định thay vì chép lỗi đó ra response.

## 5. Why & Trade-offs

Cách truyền dependency phù hợp khi handler cần được test độc lập hoặc khi chương trình có nhiều cách khởi tạo client. Cần thống nhất nơi tạo và nơi đóng từng tài nguyên, nhất là khi startup thất bại giữa chừng. Build nên phát hiện lookup nil sớm để lỗi xuất hiện lúc khởi tạo thay vì lúc có request.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/effective_go#interfaces)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
