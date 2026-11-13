# Session 032 — Bài tập: Goroutines, channels và select

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Squares(ctx context.Context, input []int, workers int) ([]int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Workers phải dương. Mỗi phần tử input được bình phương đúng một lần và kết quả phải giữ thứ tự đầu vào, dù các worker xong khác thứ tự. Input rỗng trả slice rỗng.
- Nếu context bị hủy, trả lỗi context và bảo đảm mọi lần gửi/nhận trên channel có đường thoát.
- Producer đóng jobs khi gửi xong; bên điều phối chờ tất cả worker rồi mới đóng results. Hàm chỉ được trả sau khi cả producer lẫn worker đã kết thúc.


### Bài tập 2 — Giải thích

Vì sao không để mỗi worker đóng channel results? Thêm buffer có sửa được lỗi đó không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../032/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
out, err := Squares(context.Background(), []int{-2, 0, 3}, 8)
fmt.Println(out, err)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for i := 0; i < workers; i++ {
	go func() {
		defer close(results)
		for job := range jobs {
			results <- job.value * job.value
		}
	}()
}
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Squares(ctx context.Context, input []int, workers int) ([]int, error) {
	panic("exercise not implemented")
}

func main() {
	values, err := Squares(context.Background(), []int{3, 1, 2}, 2)
	fmt.Println(values, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Once{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
