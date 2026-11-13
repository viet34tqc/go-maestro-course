# Session 012 — Bài tập: Interfaces, method sets và assertions

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ReadName(any) bằng cách kiểm tra Namer với hai kết quả gồm giá trị và ok. Nếu đầu vào không đáp ứng Namer, hàm cần trả chuỗi rỗng cùng false. Nếu đầu vào là interface chứa con trỏ *Device nil, assertion vẫn thành công; vì Name đã tự xử lý nil, kết quả cần là "(nil)", true. Hãy giữ khác biệt giữa không có phương thức cần dùng và có phương thức nhưng receiver đang nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao Device không đáp ứng Namer nhưng *Device có? Nhúng interface có tạo kế thừa như lớp cha/con không? Khi nào interface bằng nil?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a03 contains an intentionally unfinished student exercise.
package a03

type Namer interface{ Name() string }
type Device struct{ Value string }

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}

type Named interface {
	Namer
	Valid() bool
}

var _ Namer = (*Device)(nil)

func ReadName(v any) (string, bool) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
