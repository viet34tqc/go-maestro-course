# Session 051 — Bài tập: Developer experience và documentation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Run(args []string, out io.Writer) error
```

Hãy giữ các hành vi sau khi triển khai:

- Run chỉ nhận đúng hai argument theo dạng check NAME. Sau khi trim NAME, nếu tên rỗng hoặc cấu trúc argument sai thì trả lỗi và không ghi output.
- Với đầu vào hợp lệ, ghi đúng checked NAME kèm xuống dòng. Nếu writer nil thì trả lỗi; nếu writer báo lỗi khi ghi thì giữ lỗi gốc để errors.Is nhận ra.
- Không gọi os.Exit bên trong Run. Việc quyết định dừng tiến trình thuộc nơi gọi hàm.


### Bài tập 2 — Giải thích

Vì sao không dùng os.Exit trong Run? README ghi go test ./... nhưng người học đang đứng ở repo root thì có vấn đề gì? Hướng dẫn cần ghi thư mục chạy và cách chạy test thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../051/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
fmt.Fprintln(out, "checked", name)
return nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"io"
	"os"
)

func Run(args []string, out io.Writer) error { panic("exercise not implemented") }
func main() {
	if err := Run([]string{"check", "reporting"}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
