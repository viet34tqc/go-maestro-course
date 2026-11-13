# Session 001 — Bài tập: Syntax, scope và control flow

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Summarize để đếm chính xác các chuỗi "up" và "down", có phân biệt chữ hoa/thường. Mọi chuỗi khác, kể cả "UP", cần được đếm trong Unknown. FirstUp phải giữ chỉ số của "up" đầu tiên; nếu không có "up", trường ấy cần bằng -1. Hàm chỉ đọc dữ liệu đầu vào và không được sửa các phần tử trong slice statuses.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên gọi strings.ToLower ngay trong Summarize? Với ba nhóm trạng thái, switch hay map dễ hiểu hơn? Nếu yêu cầu thay đổi thì chọn cách nào?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
x := 7
if x := 2; x > 0 { fmt.Println(x) }
for i := 0; i < 3; i++ { if i == 1 { continue }; fmt.Print(i) }
fmt.Println("", x)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
first := -1
for i, state := range []string{"up", "down"} {
    if state == "up" { first := i; _ = first }
}
fmt.Println(first)
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a17 contains the student exercise.
package a17

type Summary struct {
	Up, Down, Unknown int
	FirstUp           int
}

func Summarize(statuses []string) Summary {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
