# Session 002 — Bài tập: Primitive types, conversions và assertions

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParsePort(any) (uint16,error) để chỉ nhận ba kiểu cụ thể là int, int64 và string. Với string, hãy dùng strconv.ParseInt ở cơ số 10 và giữ nguyên quy tắc đọc của nó, không tự bỏ khoảng trắng. Sau khi đọc được số, hàm chỉ chấp nhận miền 1..65535 rồi mới chuyển sang uint16. Float, uint16, nil, số bị tràn khi parse và những kiểu khác đều cần được trả bằng lỗi thay vì cố chuyển đổi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao không dùng uint16(value.(int)) ngay? Khi nào nên nhận int64 thay any để kiểm tra kiểu từ lúc biên dịch?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
var v any = int64(80)
_, ok := v.(int)
n := int64(257)
fmt.Println(ok, uint8(n), 5/2, float64(5)/2)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
n := int64(65537)
port := uint16(n)
fmt.Println(port)
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a18 contains the student exercise.
package a18

func ParsePort(value any) (uint16, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
