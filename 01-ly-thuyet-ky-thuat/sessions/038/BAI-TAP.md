# Session 038 — Bài tập: Deterministic testing

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Retry(ctx context.Context, attempts int, fn func() error) error
```

Hãy giữ các hành vi sau khi triển khai:

- Attempts phải lớn hơn 0 và fn không được nil. Nếu context đã hủy, Retry phải trả lỗi context mà không gọi thêm fn.
- Chỉ thử lại khi errors.Is nhận ra ErrTemporary. Nếu fn thành công hoặc trả lỗi khác, dừng ngay ở lần đó.
- Nếu đã dùng hết attempts, trả lỗi tạm thời cuối cùng. Không thêm sleep vào bài này vì chưa mô phỏng khoảng chờ giữa các lượt.


### Bài tập 2 — Giải thích

Vì sao không chỉ kiểm tra helper nội bộ được gọi? Thử lại create-payment cần điều kiện gì ngoài ErrTemporary?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../038/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for i := 0; i < attempts; i++ {
	if fn() == nil {
		return nil
	}
}
return ErrTemporary
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary")

func Retry(ctx context.Context, attempts int, fn func() error) error {
	panic("exercise not implemented")
}
func main() {
	calls := 0
	err := Retry(context.Background(), 3, func() error {
		calls++
		if calls < 2 {
			return ErrTemporary
		}
		return nil
	})
	fmt.Println(calls, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
