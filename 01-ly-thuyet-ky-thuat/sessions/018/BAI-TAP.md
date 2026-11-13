# Session 018 — Bài tập: Struct embedding

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết NewRequest và tạo kết quả bằng literal có ghi rõ tên trường, trong đó Metadata được tạo lồng bên trong Request. Tenant không được rỗng và path phải bắt đầu bằng dấu /; đầu vào không đạt cần được trả bằng lỗi. Hãy giữ Metadata là trường nhúng như khai báo có sẵn. Request.Label và Metadata.Label vẫn phải có kết quả riêng theo đúng hai phương thức đã khai báo, không thay chúng thành một cách gọi duy nhất.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu phương thức Metadata gọi Label, nó có tự chuyển sang Request.Label không? Vì sao Request{Tenant:"x"} không biên dịch?



## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Package a10 contains an intentionally unfinished student exercise.
package a10

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func NewRequest(tenant, path string) (Request, error) {
	panic("exercise not implemented")
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
