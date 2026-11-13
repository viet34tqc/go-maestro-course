# Session 031 — Bài tập: Context fundamentals và propagation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu ctx đã bị hủy hoặc hết hạn trước khi hàm bắt đầu, trả lỗi context và không gọi lookup.
- Lấy tenant từ context để kiểm tra; tenant rỗng hoặc chỉ có khoảng trắng phải trả ErrTenant. Khi tenant hợp lệ mà lookup là nil, trả lỗi thay vì gọi một hàm nil.
- Tạo context con từ ctx với thời hạn tối đa 250ms; nếu cha có thời hạn ngắn hơn thì phải tuân theo mốc đó. Truyền tenant nguyên giá trị cho lookup.
- Nếu lookup lỗi, bên gọi vẫn nhận ra lỗi gốc qua errors.Is. Sau khi lookup trả nil, kiểm tra context con trước khi trả thành công. Luôn gọi cancel để giải phóng tài nguyên của context con.


### Bài tập 2 — Giải thích

Nếu thay r.Context() bằng context.Background() trước khi gọi DB, điều gì xảy ra khi client ngắt kết nối? Kiểm tra việc truyền tín hiệu hủy thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../031/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
ctx, cancel := context.WithCancel(WithTenant(context.Background(), "a"))
cancel()
calls := 0
_, err := ResolveTenant(ctx, func(context.Context, string) (string, error) { calls++; return "ok", nil })
fmt.Println(calls, errors.Is(err, context.Canceled))
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	_, _ = ResolveTenant(WithTenant(ctx, "a"), lookup)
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
	"strings"
	"time"
)

type tenantKey struct{}

func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

var ErrTenant = errors.New("tenant required")

func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error) {
	panic("exercise not implemented")
}

func main() {
	ctx := WithTenant(context.Background(), "demo")
	name, err := ResolveTenant(ctx, func(ctx context.Context, tenant string) (string, error) { return "tenant:" + tenant, ctx.Err() })
	fmt.Println(name, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
	_ = time.Second
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
