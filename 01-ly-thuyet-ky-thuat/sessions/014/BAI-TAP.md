# Session 014 — Bài tập: Useful zero value

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Add, Has và Len sao cho chỉ khai báo var s Set là đã dùng được. Add cần tạo map ở lần đầu thật sự có ghi dữ liệu, còn các thao tác đọc phải hoạt động ngay khi map còn nil. Nếu thêm lại một giá trị đã có, số phần tử không được tăng. Chuỗi rỗng vẫn là key hợp lệ và phải được xử lý như các chuỗi khác.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. var s Set dùng được có nghĩa là var p *Set cũng dùng được không? Copy Set sau Add có tạo dữ liệu độc lập không? Có thể ghi từ nhiều goroutine không?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a07 contains an intentionally unfinished student exercise.
package a07

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	panic("exercise not implemented")
}
func (s *Set) Has(v string) bool {
	panic("exercise not implemented")
}
func (s *Set) Len() int {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
