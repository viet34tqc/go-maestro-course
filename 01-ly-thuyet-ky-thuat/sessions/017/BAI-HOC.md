# Session 017 — Functional options và closures

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo client bằng các option chạy theo thứ tự. Bạn cũng sẽ biết cách trả lỗi khi option sai.

## 2. Fundamental concepts

Functional option là một tùy chọn được biểu diễn bằng hàm. Thay vì đưa một struct cấu hình cho NewClient, bạn có thể truyền các hàm như WithName("edge"); mỗi hàm yêu cầu một thay đổi có tên rõ ràng. NewClient tạo cấu hình mặc định trước, rồi lần lượt áp dụng những yêu cầu đó.

WithName không nhất thiết sửa client ngay tại lúc bạn gọi nó. Nó trả một hàm nhỏ nhớ giá trị name đã nhận; kiểu hàm giữ biến ở phạm vi bên ngoài như vậy gọi là closure. Trong lab, Option còn trả error để giá trị sai được báo trong quá trình tạo client, thay vì để client được dùng rồi mới thất bại.

Ví dụ sau lược bỏ kiểm tra lỗi để bạn tập trung vào thứ tự áp dụng option. Client bắt đầu với tên default, sau đó nhận hai hàm đổi tên lần lượt thành a và b. Bạn có thể lưu toàn bộ chương trình thành main.go để quan sát tên cuối cùng.

## 3. Mental model

Mỗi functional option là một thao tác nhỏ sửa cấu hình trước khi tạo đối tượng. Hãy theo dõi thứ tự áp dụng options và thời điểm validation; hai options cùng sửa một field có thể tạo kết quả phụ thuộc thứ tự.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Client struct{ Name string }
type Option func(*Client)

func WithName(s string) Option { return func(c *Client) { c.Name = s } }

func main() {
	c := &Client{Name: "default"}
	for _, option := range []Option{WithName("a"), WithName("b")} {
		option(c)
	}
	fmt.Println(c.Name)
}

// Output:
// b
```

Kết quả là b vì option thứ hai chạy sau và gán lại cùng trường Name. Không có quy tắc tự phát hiện hai option đang xung đột; kết quả phụ thuộc thứ tự mà constructor áp dụng chúng. Lab giữ quy tắc chạy sau thắng này và bổ sung lỗi khi giá trị không hợp lệ.

Một biến có kiểu hàm cũng có thể nil khi chưa được gán hàm nào. Đoạn bổ sung kiểm tra tình huống đó; nếu gọi option ngay thay vì kiểm tra, chương trình sẽ panic. Bạn đặt đoạn này trong main với kiểu Option và import fmt đã có.

```go
var option Option
fmt.Println(option == nil) // true; không được gọi hàm nil
```

## 5. Why & Trade-offs

Cách cấu hình bằng hàm hữu ích khi API có nhiều lựa chọn và muốn thêm lựa chọn mới mà không đổi chữ ký NewClient. Với chỉ hai trường đơn giản, một struct cấu hình có thể dễ đọc hơn vì người dùng thấy tất cả lựa chọn tại một chỗ. Hãy chọn cách giúp người gọi hiểu yêu cầu, không chỉ chọn vì tên pattern quen thuộc.

Option nên tập trung sửa cấu hình trong bộ nhớ. Nếu một option mở socket rồi option sau trả lỗi, việc NewClient trả nil không tự đóng socket đã mở. Một cách dễ quản lý hơn là áp dụng và kiểm tra toàn bộ cấu hình trước, rồi mới tạo các tài nguyên cần đóng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Function_types](https://go.dev/ref/spec#Function_types); [Effective Go](https://go.dev/doc/effective_go).
