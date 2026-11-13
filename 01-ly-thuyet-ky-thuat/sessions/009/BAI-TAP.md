# Session 009 — Bài tập: Pointers, receivers và ownership

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Clone(Device) Device để trả một bản giữ đủ các trường của thiết bị nguồn. Tags của bản mới cần có mảng riêng: khi sửa một nhãn của bản mới, nhãn trong bản nguồn không được thay đổi, và ngược lại. Sau khi Clone trả về, bạn có thể dùng Rename đã có để đổi tên bản mới; tên của thiết bị nguồn vẫn phải được giữ nguyên.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Phương thức nhận con trỏ có bắt buộc dữ liệu nằm trên heap không? Vì sao phương thức nhận bản sao vẫn có thể sửa phần tử slice của bản gốc?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a02 contains an intentionally unfinished student exercise.
package a02

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(name string) { d.Name = name }

func Clone(d Device) Device {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
