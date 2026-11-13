# Session 026 — Bài tập: Generics và type constraints

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Unique[T comparable] để loại phần tử trùng và giữ thứ tự xuất hiện đầu tiên. Kết quả phải có mảng riêng, để sửa các phần tử của slice kết quả không làm đổi slice đầu vào. Khi đầu vào nil hoặc rỗng, hàm cần trả slice rỗng nhưng khác nil. Hãy giữ lời giải dùng được cho cả int và kiểu string có tên mới, thay vì viết riêng thuật toán chỉ cho một kiểu.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao any không đủ để dùng T làm key map? Điều gì xảy ra với float64 NaN hoặc struct có trường interface chứa dữ liệu không so sánh được?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a16 contains an intentionally unfinished student exercise.
package a16

func Unique[T comparable](in []T) []T {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
