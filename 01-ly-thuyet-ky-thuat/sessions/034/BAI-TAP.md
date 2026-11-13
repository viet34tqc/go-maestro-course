# Session 034 — Bài tập: Concurrency và cancellation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Từ chối limit nhỏ hơn 1 hoặc fn nil. Nếu context đã hủy trước khi bắt đầu thì không gọi callback.
- Trong mỗi lần Map, số callback chạy đồng thời không vượt limit. Kết quả thành công phải giữ thứ tự input, bất kể thứ tự hoàn thành.
- Khi callback lỗi hoặc context bị hủy, trả nil result cùng lỗi mà bên gọi còn nhận ra nguyên nhân. Trước khi trả về ở mọi nhánh, phải chờ toàn bộ worker kết thúc.


### Bài tập 2 — Giải thích

Limit 4 trong Map có bảo vệ pool DB 20 kết nối khi có 100 request không? Có nên trả kết quả đã làm được khi một callback (hàm được truyền vào) lỗi?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../034/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
go func() { out[0] = fn(input[0]) }()
return out, nil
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

// Limit is per Map invocation, not global across requests. fn must honor ctx.
func Map(ctx context.Context, limit int, in []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	panic("exercise not implemented")
}
func main() {
	v, err := Map(context.Background(), 2, []int{3, 1}, func(_ context.Context, n int) (int, error) { return n * n, nil })
	fmt.Println(v, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
