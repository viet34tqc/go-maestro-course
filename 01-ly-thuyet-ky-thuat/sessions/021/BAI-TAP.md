# Session 021 — Bài tập: Deferred cleanup

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Process để sau khi nhận reader hợp lệ, hàm luôn Close đúng một lần trên mọi đường trả về. Hàm cần đọc toàn bộ dữ liệu trước khi gọi use; nếu đọc lỗi, nó không được gọi use với dữ liệu chưa hoàn chỉnh. Nếu use nil, hàm vẫn phải đóng reader trước khi trả lỗi. Hãy dùng errors.Join để giữ cả lỗi đọc/use và lỗi Close, thay vì để lỗi sau ghi đè lỗi trước.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao defer trong vòng lặp giữ tài nguyên đến cuối hàm? Đối số của defer được tính lúc nào? Có nên để lỗi Close ghi đè lỗi xử lý chính?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a14 contains an intentionally unfinished student exercise.
package a14

import (
	"io"
)

func Process(r io.ReadCloser, use func([]byte) error) (err error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
