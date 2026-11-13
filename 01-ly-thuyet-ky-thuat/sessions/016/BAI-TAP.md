# Session 016 — Bài tập: Options struct

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Normalize để kiểm tra và điền mặc định cho Options mà không sửa cấu hình của bên gọi. Nếu Timeout bằng 0, kết quả cần dùng 1s; nếu Limit bằng 0, kết quả cần dùng 20. Giá trị dương đã được cung cấp phải được giữ nguyên. Nếu bất kỳ trường nào âm, hàm cần trả lỗi thay vì đổi giá trị ấy thành mặc định.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu Limit=0 phải nghĩa là không giới hạn, làm sao phân biệt với việc chưa cung cấp Limit? Có nên tự đổi số âm thành mặc định?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a05 contains an intentionally unfinished student exercise.
package a05

import (
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func Normalize(o Options) (Options, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
