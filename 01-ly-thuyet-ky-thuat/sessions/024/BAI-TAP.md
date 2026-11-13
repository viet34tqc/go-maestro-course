# Session 024 — Bài tập: Panic, recover và error boundaries

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết RunOwned để nhận trách nhiệm quản lý resource khác nil rồi Close đúng một lần sau operation. Quy tắc đóng ấy vẫn áp dụng nếu callback nil, trả lỗi hoặc panic. Kết quả cần dùng errors.Join để giữ lỗi operation, lỗi được chuyển từ panic và lỗi Close; nếu giá trị panic là error, errors.Is vẫn phải tìm được nguyên nhân gốc.

   Hàm chỉ bắt panic đồng bộ trong goroutine hiện tại và không được nuốt panic do chính Close gây ra. Bài không yêu cầu hỗ trợ interface khác nil nhưng chứa con trỏ nil. Hãy giữ các giới hạn đó rõ ràng thay vì cố bắt mọi tình huống ngoài phạm vi callback.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên recover mọi hàm để dịch vụ luôn tiếp tục chạy không? Nếu callback tạo goroutine mới rồi goroutine đó panic, RunOwned có bắt được không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
trace := func() (n int) {
    defer func(){ n++ }()
    defer func(){ n *= 2 }()
    return 3
}
fmt.Println(trace())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func broken() {
    recover()
    panic("boom")
}
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a25 contains the student exercise.
package a25

import (
	"io"
)

func RunOwned(resource io.Closer, operation func() error) (err error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
