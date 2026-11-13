# Session 005 — Zero value, nil và data presence

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách dùng pointer trong Patch để phân biệt giữ nguyên với đặt false hoặc xóa Tags.

## 2. Fundamental concepts

Một giá trị mặc định như false chưa đủ để cho biết bên gọi muốn thay đổi gì. Trong một Patch, false có thể nghĩa là tắt tính năng, nhưng cũng có thể chỉ xuất hiện vì bên gọi không điền trường. Bài dùng pointer để giữ dấu hiệu đã cung cấp: nil pointer nghĩa là giữ nguyên, còn pointer tới false nghĩa là chủ động tắt Enabled.

Tags còn có hai dạng đều dài 0 là slice nil và slice rỗng khác nil. Pointer tới nil slice yêu cầu đặt Tags về nil, trong khi pointer tới slice rỗng yêu cầu giữ một danh sách rỗng khác nil. Khi Apply trả Settings mới, nó còn phải copy dữ liệu đã chọn để bản kết quả không tiếp tục dùng chung mảng với base hoặc patch.

Với error interface, nil cũng cần được đọc cẩn thận. Một con trỏ lỗi nil khi đưa vào interface vẫn mang kiểu cụ thể, nên interface ấy khác nil; đó là typed nil. ValidateName cần trả nil trực tiếp khi hợp lệ để bên gọi không nhận nhầm một error khác nil.

Ví dụ sau so sánh hai slice cùng có độ dài 0 và một error chứa con trỏ nil. Hãy quan sát riêng độ dài, phép so slice với nil và phép so error với nil. Chúng trả lời các câu hỏi khác nhau, dù dữ liệu có vẻ đều đang rỗng.

## 3. Mental model

Không có dữ liệu và có dữ liệu mang giá trị 0 là hai thông điệp khác nhau. Khi thiết kế type, hãy hỏi caller có cần phân biệt hai trường hợp này không, rồi mới chọn value, pointer hoặc một kiểu biểu diễn presence.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type ValidationError struct{}

func (*ValidationError) Error() string { return "invalid" }

func main() {
	var tags []string
	empty := []string{}
	var p *ValidationError
	var err error = p
	fmt.Println(len(tags), len(empty), tags == nil, empty == nil, err == nil)
}

// Output:
// 0 0 true false false
```

Hai độ dài đều bằng 0 nhưng chỉ tags là nil; empty đã được tạo thành một slice rỗng khác nil. Error err khác nil vì nó đang giữ kiểu *ValidationError cùng giá trị pointer nil. Việc Error của kiểu đó có thể nhận nil không thay đổi kết quả so sánh interface.

Đoạn bổ sung đặt false vào một biến rồi lấy địa chỉ của nó. p khác nil cho biết giá trị đã được cung cấp, còn *p=false mới là lựa chọn cần ghi. Bạn đặt đoạn này trong main để thấy vì sao pointer giữ được cả sự hiện diện lẫn giá trị.

```go
enabled := false
p := &enabled
fmt.Println(p != nil, *p) // true false: có cung cấp giá trị false
```

## 5. Why & Trade-offs

Pointer trong một API Go có thể đủ để diễn đạt giữ nguyên hoặc đặt một giá trị mới. Nhưng khi decode JSON vào struct mới, cả trường bị thiếu lẫn trường null thường đều tạo pointer nil, nên pointer đơn thuần không giữ đủ ba trạng thái của JSON. Nếu API cần phân biệt chúng, hãy dùng kiểu có cờ Present/Valid và cách đọc JSON phù hợp.

Copy Tags cần thêm bộ nhớ nhưng giúp bên gọi sửa kết quả mà không ảnh hưởng nguồn. Cần giữ riêng nil với rỗng khác nil trong bài này, nên cách clone không được vô tình biến mọi slice rỗng thành nil. Quy tắc ấy thuộc yêu cầu của Apply, không phải yêu cầu mặc định cho mọi slice trong Go.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#The_zero_value](https://go.dev/ref/spec#The_zero_value); [Go official: faq#nil_error](https://go.dev/doc/faq#nil_error); [Go official: json@go1.25.0](https://pkg.go.dev/encoding/json@go1.25.0).
