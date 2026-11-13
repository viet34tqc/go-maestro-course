# Session 015 — Bài tập: Constructor validation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết NewEndpoint để nhận URL tuyệt đối dùng http hoặc https và có hostname. Nếu URL có thông tin tên đăng nhập/mật khẩu, constructor phải từ chối dù các phần khác có vẻ hợp lệ. Khi dữ liệu không hợp lệ, hàm cần trả Endpoint rỗng cùng lỗi; khi hợp lệ, nó giữ URL để String có thể đọc lại. Hãy giữ raw là trường riêng để package ngoài không sửa chuỗi đã kiểm tra trực tiếp.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Kiểm tra URL trong bài có ngăn SSRF hoặc chứng minh máy chủ truy cập được không? Có nên gửi request kiểm tra mạng ngay trong hàm khởi tạo?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a08 contains an intentionally unfinished student exercise.
package a08

type Endpoint struct{ raw string }

func (e Endpoint) String() string { return e.raw }

func NewEndpoint(raw string) (Endpoint, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
