# Session 008 — Bài tập: Strings, bytes, runes và Unicode

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParseLabel theo quy tắc sau: bỏ khoảng trắng ngoài cùng, nhận tên ASCII bắt đầu bằng chữ, sau đó chỉ có chữ/số/_/-, rồi đến dấu : và cổng chỉ gồm chữ số trong miền 1..65535. Khi thành công, tên được chuyển thành chữ thường. Nếu đầu vào có UTF-8 không hợp lệ, hàm cần trả lỗi thay vì tiếp tục phân tích dữ liệu.

   PrefixRunes cần trả tối đa n mã Unicode của chuỗi. Nếu n âm hoặc chuỗi không phải UTF-8 hợp lệ, hàm phải báo lỗi. Bài chỉ yêu cầu cắt theo rune; bạn không cần hứa rằng kết quả giữ trọn mọi cụm ký tự nhìn thấy trên màn hình.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao cắt theo rune vẫn có thể tách một ký tự nhìn thấy? Khi nào strings.Cut dễ hiểu hơn regex?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
s := "Aé"
fmt.Println(len(s), utf8.RuneCountInString(s))
for i, r := range s { fmt.Printf("%d:%U ",i,r) }
fmt.Println()
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
s := "ệx"
head := s[:1]
fmt.Println(utf8.ValidString(head))
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a23 contains the student exercise.
package a23

func ParseLabel(raw string) (string, uint16, error) {
	panic("exercise not implemented")
}
func PrefixRunes(s string, n int) (string, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
