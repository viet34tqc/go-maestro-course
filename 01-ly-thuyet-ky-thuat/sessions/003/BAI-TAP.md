# Session 003 — Bài tập: Functions, closures, variadic và method values

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewSequence, Labeler.Label và MapLabels. Mỗi sequence được tạo cần giữ bộ đếm riêng, còn Label phải dùng value receiver như yêu cầu. MapLabels nhận nhiều chuỗi qua ...string và gọi callback theo đúng thứ tự các chuỗi đó. Khi callback gặp lỗi đầu tiên, hàm phải dừng, trả nil slice và lỗi được bọc bằng %w thay vì trả danh sách làm dở.

   Callback nil luôn là lỗi, kể cả khi không có chuỗi đầu vào. Nếu callback hợp lệ nhưng không có chuỗi nào để xử lý, MapLabels vẫn cần thành công và trả slice rỗng khác nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Khi nào truyền một hàm là đủ, khi nào cần interface? Bộ đếm trong closure có an toàn khi nhiều goroutine cùng gọi không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
l := Labeler{Prefix:"a:"}
f := l.Label
l.Prefix = "b:"
seq := NewSequence(0)
fmt.Println(f("x"), seq(), seq())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func broken(inputs []string) []func() string {
    var current string
    var fs []func() string
    for _, current = range inputs { fs = append(fs, func() string { return current }) }
    return fs
}
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a19 contains the student exercise.
package a19

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string {
	panic("exercise not implemented")
}
func NewSequence(start int) func() int {
	panic("exercise not implemented")
}
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
