# Session 025 — Bài tập: Time, timezone, DST và calendar arithmetic

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết DayWindow để gọi clock được truyền vào đúng một lần, chuyển thời điểm ấy sang loc rồi chọn ngày địa phương. Hàm trả khoảng từ nửa đêm đầu ngày đến nửa đêm ngày kế, dùng AddDate và không gồm điểm cuối. Nếu clock hoặc location nil, hàm cần báo lỗi thay vì chọn ngầm một giá trị khác.

   Epoch chỉ được nhận đơn vị "s" hoặc "ms" và phải trả thời điểm ở UTC. Với mili giây, phần độ chính xác ấy cần được giữ cả khi epoch âm. Các test DST dùng tzdata nhúng để không phụ thuộc hệ điều hành của máy chạy; lời giải vẫn cần đúng với ngày 23 giờ và 25 giờ.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao Add(24*time.Hour) khác AddDate(0,0,1)? Nên dùng == hay Equal để so thời điểm nhận từ hai nguồn?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
t := time.Unix(0,0).UTC()
z := time.FixedZone("plus7",7*3600)
u := t.In(z)
fmt.Println(t.Equal(u), t == u, u.Hour())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
start := time.Date(2025,3,9,0,0,0,0,loc)
end := start.Add(24*time.Hour)
// loc = America/New_York
fmt.Println(end.Hour())
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a26 contains the student exercise.
package a26

import (
	"time"
)

func DayWindow(now func() time.Time, loc *time.Location) (time.Time, time.Time, error) {
	panic("exercise not implemented")
}
func Epoch(value int64, unit string) (time.Time, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
