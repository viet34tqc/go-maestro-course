# Session 040 — Bài tập: Dependencies và repeatable builds

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Digest(files map[string]string) string
```

Hãy giữ các hành vi sau khi triển khai:

- Hai map có cùng key và nội dung phải tạo cùng digest dù được thêm phần tử theo thứ tự khác. Digest trả về là SHA-256 dạng hex 64 ký tự.
- Thay key hoặc nội dung phải làm thay digest trong những trường hợp test. Hãy sắp key và ghi độ dài trước từng phần để tránh ghép chuỗi nhập nhằng.
- Không sửa input. Map nil được xem là bộ tệp rỗng hợp lệ, không phải lỗi.


### Bài tập 2 — Giải thích

Vì sao chạy trong workspace thành công nhưng GOWORK=off thất bại? go.sum có phải lockfile giống package-lock không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../040/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for name, value := range files {
	fmt.Fprint(&buffer, name, value)
}
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

func Digest(files map[string]string) string { panic("exercise not implemented") }
func main()                                 { fmt.Println(Digest(map[string]string{"go.mod": "go 1.25.0", "main.go": "package main"})) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
