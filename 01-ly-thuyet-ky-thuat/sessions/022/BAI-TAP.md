# Session 022 — Bài tập: io.Reader, io.Writer và streaming

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết CopyBounded để copy từng phần mà không giữ toàn bộ input trong bộ nhớ. Hàm chỉ được ghi tối đa max byte; nếu nguồn còn ít nhất một byte nữa, nó trả ErrTooLarge và chỉ lấy khỏi nguồn tối đa max+1 byte. Phần đầu ra đã ghi vẫn được giữ khi có lỗi, để bên gọi biết công việc đã tiến đến đâu.

   Hàm phải trả lại lỗi đọc hoặc ghi, đồng thời từ chối max âm và src/dst là interface nil. Nó không được tự Close src hoặc dst vì bên gọi vẫn giữ trách nhiệm quản lý hai tài nguyên ấy. Reader phải tuân thủ quy tắc io và có tiến triển phù hợp; interface chứa con trỏ nil thuộc kiểu cụ thể nằm ngoài phạm vi phải hỗ trợ.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có thể ghi từng phần thẳng vào Writer bất kỳ mà bảo đảm không đổi đầu ra nếu input quá lớn không? Đọc thử thêm một byte làm thay đổi vị trí đọc thế nào?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
r := strings.NewReader("abc")
buf := make([]byte,2)
n1,e1 := r.Read(buf)
fmt.Println(n1,string(buf[:n1]),e1)
n2,e2 := r.Read(buf)
fmt.Println(n2,string(buf[:n2]),e2)
n3,e3 := r.Read(buf)
fmt.Println(n3,e3 == io.EOF)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
buf := make([]byte,8)
n, err := r.Read(buf)
if err != nil { return err }
_, err = dst.Write(buf[:n])
return err
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a24 contains the student exercise.
package a24

import (
	"errors"
	"io"
)

var ErrTooLarge = errors.New("input exceeds limit")

func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
