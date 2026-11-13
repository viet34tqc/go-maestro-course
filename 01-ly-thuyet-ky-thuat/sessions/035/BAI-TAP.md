# Session 035 — Bài tập: Resource ownership và graceful shutdown

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error)
```

Hãy giữ các hành vi sau khi triển khai:

- Cleanup phải được gọi đúng một lần dù Stop trả ở nhánh nào. Nếu cleanup lỗi, bên gọi vẫn phải tìm được lỗi ấy bằng errors.Is, kể cả khi drain cũng lỗi.
- Nếu ctx đã hết hạn hoặc bị hủy trước bước drain, không gọi drain nhưng vẫn thực hiện cleanup.
- Nếu có gọi drain, truyền chính ctx nhận được và yêu cầu drain hợp tác khi hủy. Sau khi drain trả nil, Stop vẫn phải trả lỗi context nếu thời hạn đã hết.
- Cleanup phải tự có giới hạn và không chờ vô hạn, vì chữ ký của callback này không nhận context.


### Bài tập 2 — Giải thích

Vì sao không tạo goroutine chạy drain rồi trả về khi timer hết? Cleanup nên dùng request context hay thời hạn riêng cho shutdown?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../035/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if err := drain(ctx); err != nil {
	return err
}
return cleanup()
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"fmt"
)

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	panic("exercise not implemented")
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
