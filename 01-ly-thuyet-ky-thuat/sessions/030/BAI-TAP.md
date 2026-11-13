# Session 030 — Bài tập: Error contracts và HTTP mapping

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Status(err error) int
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu err là nil, Status trả 200. Nếu errors.Is nhận ra ErrMissing, trả 404; nếu nhận ra ErrConflict, trả 409. Các lỗi còn lại trả 500.
- Việc nhận diện phải hoạt động cả khi lỗi đã được bọc hoặc gộp. Nếu cùng khớp hai loại, xét ErrMissing trước ErrConflict.
- Một lỗi mới chỉ có cùng nội dung missing không được xem là ErrMissing; trường hợp này vẫn phải trả 500.


### Bài tập 2 — Giải thích

Vì sao fmt.Errorf("missing: %v", ErrMissing) khác %w? Lỗi chứa cả hai loại sẽ chọn status nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../030/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if err.Error() == "missing" {
	return 404
}
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")
var ErrConflict = errors.New("conflict")

func Status(err error) int { panic("exercise not implemented") }
func main()                { fmt.Println(Status(fmt.Errorf("lookup device: %w", ErrMissing))) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
