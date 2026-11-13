# Session 039 — Bài tập: Automated quality gates

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Check(results []Result) error
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu không có Result nào, Check phải trả lỗi thay vì coi như mọi bước đã đạt. Tên rỗng, chỉ có khoảng trắng hoặc trùng nhau cũng phải bị từ chối.
- Nếu mọi Result đều có Err bằng nil, trả nil. Nếu có lỗi, báo failed gates: rồi tới các tên được sắp tăng dần, ngăn bằng dấu phẩy và một khoảng trắng.
- Check chỉ tổng hợp danh sách đã nhận; không chạy lệnh hệ thống để tạo hoặc kiểm tra lại các Result.


### Bài tập 2 — Giải thích

CI xanh nhưng không có package test nào chạy đã đủ chưa? go vet có thay được race detector không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../039/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if len(results) == 0 {
	return nil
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

type Result struct {
	Name string
	Err  error
}

func Check(results []Result) error { panic("exercise not implemented") }
func main()                        { fmt.Println(Check([]Result{{Name: "vet"}, {Name: "tests"}})) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
