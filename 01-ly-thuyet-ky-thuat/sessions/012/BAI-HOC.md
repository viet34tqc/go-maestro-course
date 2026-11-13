# Session 012 — Interfaces, method sets và assertions

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách kiểm tra interface an toàn. Bạn cũng sẽ biết cách phân biệt interface nil với interface chứa con trỏ nil.

## 2. Fundamental concepts

Interface mô tả những phương thức mà một giá trị cần có để được dùng ở một vị trí. Chẳng hạn, hàm chỉ cần đọc tên có thể nhận Namer, thay vì phụ thuộc toàn bộ Device. Go tự kiểm tra các phương thức của kiểu, nên bạn không cần khai báo một câu lệnh implements riêng.

Mỗi kiểu có một tập phương thức, gọi là method set. Trong bài này, Name được khai báo với receiver *Device, vì vậy *Device đáp ứng Namer còn Device thì không. Việc Go tự lấy địa chỉ khi gọi một phương thức trên biến Device không thay đổi quy tắc kiểm tra đó khi gán giá trị vào interface.

Interface còn giữ cả kiểu cụ thể lẫn giá trị bên trong. Nếu nó chứa một *Device có giá trị nil, interface vẫn biết kiểu *Device nên chưa bằng nil; trường hợp này thường gọi là typed nil. Muốn kiểm tra giá trị có đáp ứng Namer hay không, bạn dùng type assertion có hai kết quả `n, ok := v.(Namer)` để nhận false thay vì gây panic khi không khớp.

Chương trình sau đưa một con trỏ *Device nil vào biến any rồi kiểm tra Namer. Trước khi chạy, bạn hãy tách ba câu hỏi: interface có bằng nil không, assertion có thành công không, và Name xử lý con trỏ nil thế nào. Toàn bộ đoạn có thể chạy như một main.go độc lập.

## 3. Mental model

Interface là danh sách hành vi mà caller cần, không phải cây phân cấp class. Hãy đọc call site trước, rồi xem method set của value hoặc pointer nào đáp ứng được danh sách đó.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Namer interface{ Name() string }
type Device struct{}

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return "router"
}

func main() {
	var p *Device
	var v any = p
	n, ok := v.(Namer)
	fmt.Println(v == nil, ok, n.Name())
}

// Output:
// false true (nil)
```

Interface v khác nil vì vẫn chứa kiểu *Device. Assertion thành công vì kiểu ấy có phương thức Name; sau đó Name trả "(nil)" nhờ chính nhánh kiểm tra d == nil trong phương thức. Nếu phương thức không tự xử lý nil, assertion thành công cũng không bảo đảm gọi phương thức sẽ an toàn.

Ở đoạn bổ sung, v giữ số nguyên 42 chứ không phải một kiểu có Name. Dạng assertion có biến ok sẽ trả false, giúp chương trình chọn nhánh xử lý dữ liệu không phù hợp mà không bị panic. Bạn dùng lại khai báo Namer và import fmt từ ví dụ trước.

```go
var v any = 42
_, ok := v.(Namer)
fmt.Println(ok) // false
```

## 5. Why & Trade-offs

Interface nhỏ giúp bên dùng diễn đạt đúng khả năng mà nó cần, đồng thời giúp viết thành phần giả để test. Khi tạo thành phần phụ thuộc, hãy quy định rõ có chấp nhận con trỏ nil bên trong interface hay không; chỉ kiểm tra interface == nil không nhận ra mọi trường hợp ấy.

Nhúng một interface vào interface khác chỉ gộp các yêu cầu phương thức. Nó không tạo dữ liệu chung hay quan hệ lớp cha/con, và cũng khác với nhúng struct mà bạn sẽ gặp ở A10.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Interface_types](https://go.dev/ref/spec#Interface_types); [Effective Go](https://go.dev/doc/effective_go).
