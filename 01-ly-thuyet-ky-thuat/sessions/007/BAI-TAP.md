# Session 007 — Bài tập: Maps, lookup và shared state

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành Increment, Snapshot và Without. Increment cần tạo map khi đầu vào nil, sửa trực tiếp map nếu nó đã tồn tại và trả map để bên gọi nhận lại bằng phép gán. Snapshot cần trả slice khác nil, sắp xếp key tăng dần và giữ mọi giá trị, kể cả 0 hoặc số âm. Without phải tạo map mới rồi bỏ key được chọn, không sửa map nguồn. Nếu nguồn nil, Without vẫn trả map rỗng khác nil để kết quả có thể dùng tiếp.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có thể dựa vào thứ tự range map để viết test không? Nếu value trong map là struct, có thể gán trực tiếp field của m[key] không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
m := map[string]int{"zero":0}
a, okA := m["zero"]
b, okB := m["missing"]
delete(m,"missing")
fmt.Println(a, okA, b, okB, len(m))
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func brokenIncrement(m map[string]int) {
    if m == nil { m = make(map[string]int) }
    m["up"]++
}
var m map[string]int
brokenIncrement(m)
fmt.Println(m == nil)
```



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a22 contains the student exercise.
package a22

type Count struct {
	Key   string
	Value int
}

func Increment(counts map[string]int, key string) map[string]int {
	panic("exercise not implemented")
}
func Snapshot(counts map[string]int) []Count {
	panic("exercise not implemented")
}
func Without(counts map[string]int, key string) map[string]int {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
