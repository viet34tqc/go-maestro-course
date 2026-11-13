# Session 023 — Bài tập: Custom serialization

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành MarshalJSON và UnmarshalJSON cho Port với miền hợp lệ từ 1 đến 65535. Đầu vào được phép là số nguyên JSON hoặc chuỗi chứa số nguyên thập phân, nhưng đầu ra phải luôn là số JSON. Hàm đọc phải từ chối null, số có phần lẻ, số dạng mũ, bool, object và số nằm ngoài miền. Nếu đọc dữ liệu mới thất bại, giá trị Port mà bên gọi đang giữ phải còn nguyên, không được bị gán dở trước khi kiểm tra xong.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao đọc vào biến tạm rồi mới gán Port? Có nên nhớ và xuất lại dạng chuỗi nếu đầu vào là chuỗi? Gọi json.Marshal(p) bên trong p.MarshalJSON gây lặp vô hạn thế nào?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a15 contains an intentionally unfinished student exercise.
package a15

type Port int

func (p Port) MarshalJSON() ([]byte, error)     { panic("exercise not implemented") }
func (p *Port) UnmarshalJSON(data []byte) error { panic("exercise not implemented") }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
