# Session 005 — Bài tập: Zero value, nil và data presence

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Apply để pointer nil trong Patch có nghĩa là giữ nguyên trường tương ứng. Pointer tới false phải thực sự tắt Enabled, không được bị bỏ qua chỉ vì giá trị là false. Với Tags, pointer tới nil slice cần đặt kết quả về nil, còn pointer tới slice rỗng khác nil phải giữ đúng dạng rỗng khác nil ấy. Tags trong kết quả phải được tách khỏi cả base lẫn patch để sửa bên này không tác động bên kia.

   ValidateName cần trả một error interface nil thật khi tên không rỗng. Nếu tên rỗng, hàm trả lỗi có dữ liệu thật; không trả biến con trỏ lỗi nil qua interface trên đường thành công.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Pointer trong struct có đủ để phân biệt JSON thiếu trường với JSON null không? Khi nào cần kiểu Option[T] giữ thêm cờ đã cung cấp?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
var tags []string
empty := []string{}
var p *ValidationError
var err error = p
fmt.Println(len(tags), len(empty), tags == nil, empty == nil, err == nil)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func brokenName(name string) error {
    var e *ValidationError
    if name == "" { e = &ValidationError{Message:"empty"} }
    return e
}
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a20 contains the student exercise.
package a20

type Settings struct {
	Enabled bool
	Tags    []string
}
type Patch struct {
	Enabled *bool
	Tags    *[]string
}
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	panic("exercise not implemented")
}
func ValidateName(name string) error {
	panic("exercise not implemented")
}
func Apply(base Settings, patch Patch) Settings {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
