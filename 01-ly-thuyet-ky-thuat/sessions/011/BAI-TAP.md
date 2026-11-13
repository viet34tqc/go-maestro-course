# Session 011 — Bài tập: Comma-ok idiom

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Lookup để trả cả giá trị và cờ cho biết key có tồn tại. Khi map có một key lưu số 0, kết quả vẫn phải có cờ true. Nếu key không có hoặc map là nil, hàm cần trả 0,false. Đừng dùng v != 0 để suy ra sự tồn tại, vì cách đó sẽ nhầm số 0 thật với dữ liệu thiếu.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. ok trong tra map, kiểm tra kiểu và nhận từ channel khác nhau thế nào? Channel đã đóng có còn trả dữ liệu trong bộ đệm không?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a12 contains an intentionally unfinished student exercise.
package a12

type Config map[string]int

func Lookup(c Config, key string) (int, bool) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
