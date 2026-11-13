# Session 010 — Bài tập: Defined types và aliases

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParseTenantID để bỏ khoảng trắng ở hai đầu đầu vào rồi kiểm tra phần còn lại. Nếu sau khi bỏ khoảng trắng không còn nội dung, hàm cần trả lỗi. Khi có nội dung, hàm trả giá trị thuộc kiểu có tên mới TenantID. LegacyTenantID phải là alias của TenantID để tên cũ và tên mới cùng chỉ một kiểu, chứ không tạo hai kiểu cần chuyển đổi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. So sánh type TenantID string với type TenantID = string. ParseTenantID có ngăn người gọi tự viết TenantID("") không? Alias giúp gì khi đổi tên kiểu trong API?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a09 contains an intentionally unfinished student exercise.
package a09

type TenantID string
type LegacyTenantID = TenantID

func (id TenantID) String() string { return string(id) }

func ParseTenantID(raw string) (TenantID, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
