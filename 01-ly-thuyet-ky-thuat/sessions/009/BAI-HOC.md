# Session 009 — Pointers, receivers và ownership

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách chọn receiver con trỏ khi cần sửa thiết bị. Bạn cũng sẽ biết cách viết Clone tách Tags khỏi bản gốc.

## 2. Fundamental concepts

Con trỏ, hay pointer, là giá trị giữ địa chỉ của một giá trị khác. Khi bạn viết `p := &d`, p trỏ đến biến d; sửa dữ liệu qua p cũng là sửa dữ liệu của d. Trong khai báo phương thức, receiver là biến đứng trước tên phương thức và cho biết phương thức đang làm việc với giá trị nào. Receiver có kiểu *Device nhận con trỏ, nên Rename có thể đổi trực tiếp Name của thiết bị mà bên gọi đang giữ.

Receiver có kiểu Device nhận một bản sao của struct. Tuy vậy, nếu struct chứa slice, bản sao ấy vẫn giữ địa chỉ của cùng mảng phần tử; sửa Tags[0] qua bản sao vẫn có thể sửa dữ liệu nguồn. Bởi vậy, việc nhận struct bằng giá trị không đồng nghĩa hàm sẽ không làm thay đổi bất cứ dữ liệu nào liên quan đến struct ấy.

Trong ví dụ sau, chương trình tạo b từ a, tách riêng Tags của b, rồi mới đổi tên và nhãn. Bạn hãy theo dõi riêng hai phần: Rename đổi Name qua con trỏ, còn lệnh append trước đó giúp nhãn của b không dùng chung mảng với a. Đây là chương trình hoàn chỉnh, có thể lưu thành main.go để chạy.

## 3. Mental model

Con trỏ cho bạn một đường tới giá trị đang nằm ở nơi khác. Trước mỗi phép sửa, hãy hỏi còn ai giữ đường tới cùng giá trị đó; pointer receiver giúp sửa receiver nhưng không tự tạo ra quy tắc ownership hoặc thread safety.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(s string) { d.Name = s }

func main() {
	a := Device{Name: "old", Tags: []string{"edge"}}
	b := a
	b.Tags = append([]string(nil), a.Tags...)
	b.Rename("new")
	b.Tags[0] = "core"
	fmt.Println(a.Name, a.Tags[0], b.Name)
}

// Output:
// old edge new
```

Kết quả cho thấy a vẫn mang tên old và nhãn edge, còn b đã có tên new. Go cho phép gọi b.Rename dù biến b có kiểu Device, vì b là biến có thể lấy địa chỉ và Go tự dùng địa chỉ ấy cho lời gọi phương thức. Sự thuận tiện khi gọi này không làm thay đổi tập phương thức dùng để kiểm tra interface ở bài sau.

Đoạn bổ sung lấy địa chỉ của d rồi gọi Rename qua p. Sau lời gọi, d.Name trở thành new vì p và d đang chỉ cùng một thiết bị. Bạn đặt đoạn này trong main và dùng lại khai báo Device cùng phương thức Rename ở trên.

```go
d := Device{Name: "old"}
p := &d
p.Rename("new")
fmt.Println(d.Name) // new
```

## 5. Why & Trade-offs

Hãy dùng receiver con trỏ khi phương thức cần thay đổi chính giá trị của bên gọi, như Rename. Việc truyền con trỏ không bắt buộc dữ liệu luôn nằm trên heap, tức vùng nhớ có thể giữ dữ liệu sau khi hàm tạo nó kết thúc; trình biên dịch lựa chọn chỗ lưu dựa trên cách dùng thực tế. Một goroutine là một luồng công việc nhẹ do Go quản lý, và con trỏ không tự ngăn hai goroutine sửa cùng dữ liệu.

Khi viết Clone, bạn cần xét từng trường nào đang chia sẻ dữ liệu với nguồn. Không áp dụng cách copy struct này máy móc cho kiểu chứa sync.Mutex: một mutex đã được dùng không được copy sang giá trị mới.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Method_sets](https://go.dev/ref/spec#Method_sets); [Effective Go](https://go.dev/doc/effective_go).
