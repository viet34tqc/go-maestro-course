# Session 020 — Bài tập: Error wrapping, Is và As

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Load để gọi fetch với ID đúng một lần. Nếu fetch thành công, hàm trả lại giá trị nhận được; nếu fetch lỗi, hàm trả chuỗi rỗng và thêm tên thao tác cùng ID vào lỗi. Hãy bọc bằng %w để errors.Is và errors.As vẫn tìm được nguyên nhân hoặc kiểu lỗi gốc. Nếu fetch nil, Load cần trả lỗi trước khi thử gọi nó.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao %v không giữ được lỗi gốc cho errors.Is như %w? Trả nguyên lỗi SQL ra ngoài có khiến người gọi phụ thuộc vào cách lưu dữ liệu không?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a13 contains an intentionally unfinished student exercise.
package a13

import (
	"errors"
)

var ErrMissing = errors.New("missing")

type SourceError struct{ Source string }

func (e *SourceError) Error() string { return "source: " + e.Source }

func Load(id string, fetch func(string) (string, error)) (string, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
