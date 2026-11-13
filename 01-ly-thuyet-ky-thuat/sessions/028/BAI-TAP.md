# Session 028 — Bài tập: Dependency injection và composition root

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Build(lookup Lookup) (http.Handler, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu lookup là nil, Build phải trả lỗi ngay thay vì tạo một handler sẽ panic khi được gọi.
- Khi handler nhận request, đọc query id và gọi lookup đúng một lần với giá trị đó. Nếu thành công, trả status 200 cùng nguyên body mà lookup cung cấp.
- Nếu lookup thất bại, trả 502 và body lookup failed có ký tự xuống dòng. Nội dung lỗi riêng tư của lookup không được xuất hiện trong phản hồi.


### Bài tập 2 — Giải thích

Nếu Build tự mở client từ biến môi trường, test và việc đóng tài nguyên khi khởi tạo thất bại bị ảnh hưởng thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../028/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
value, err := lookup(id)
if err != nil {
	http.Error(w, err.Error(), 502)
}
fmt.Fprint(w, value)
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"net/http"
)

type Lookup func(string) (string, error)

func Build(lookup Lookup) (http.Handler, error) { panic("exercise not implemented") }
func main() {
	h, err := Build(func(id string) (string, error) { return "device:" + id, nil })
	fmt.Printf("handler=%t error=%v\n", h != nil, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
