# Session 006 — Bài tập: Arrays, slices và backing arrays

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết WindowCopy và kiểm tra điều kiện 0 <= start <= end <= len(src) trước khi cắt dữ liệu. Khi hợp lệ, kết quả gồm phần src[start:end] rồi đến các phần tử tail trong một slice có mảng riêng. Hàm không được sửa src hoặc tail, và kết quả không được giữ mảng chứa phần tử của hai nguồn ấy. Nếu đầu vào không hợp lệ, hàm trả nil,error; nếu đoạn hợp lệ nhưng rỗng, hàm trả slice rỗng khác nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. src[a:b:b] có thay được copy slice không? Khi nào nên giữ đoạn nhìn vào dữ liệu nguồn thay vì tạo bản mới?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
a := [3]int{1,2,3}
b := a
b[0] = 9
s := a[:2]
s[1] = 8
fmt.Println(a, b, len(s), cap(s))
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
src := make([]int, 3, 5)
copy(src, []int{1,2,3})
out := src[1:2]
out = append(out, 9)
fmt.Println(src)
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a21 contains the student exercise.
package a21

func WindowCopy(src []int, start, end int, tail ...int) ([]int, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
