# Session 019 — Bài tập: Delegation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewCountingReader và Read để mỗi lần đọc chỉ gọi reader bên trong đúng một lần. Sau lời gọi, lớp bọc cần cộng n vào tổng rồi trả nguyên n và error, kể cả khi vừa có byte đọc được vừa có lỗi. Constructor phải từ chối interface nil vì không có reader để dùng. Bài không yêu cầu hỗ trợ interface khác nil nhưng chứa một con trỏ nil thuộc kiểu reader cụ thể.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu nhúng io.Reader thay vì giữ trong trường có tên, điều gì thay đổi? Nếu nhúng kiểu reader cụ thể có WriteTo, liệu có đường gọi bỏ qua bộ đếm không? Gặp EOF có nên xóa bộ đếm không?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a11 contains an intentionally unfinished student exercise.
package a11

import (
	"io"
)

type CountingReader struct {
	inner io.Reader
	bytes int
}

func (r *CountingReader) Bytes() int { return r.bytes }

func NewCountingReader(inner io.Reader) (*CountingReader, error) {
	panic("exercise not implemented")
}
func (r *CountingReader) Read(p []byte) (int, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
