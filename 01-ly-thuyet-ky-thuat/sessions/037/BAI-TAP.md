# Session 037 — Bài tập: Upstream HTTP client engineering

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Client không được nil và phải có Timeout dương. Base URL cần scheme http/https, host hợp lệ và không chứa username/password.
- Thêm /device vào base path, mã hóa tenant trong query bằng net/url và gửi Bearer auth. Không ghép thẳng tenant vào chuỗi URL.
- Khi status khác 200, trả StatusError; đóng body ở mọi response đã nhận thành công. Lỗi gọi HTTP phải được giữ để errors.Is nhận ra nguyên nhân.
- Với status 200, body không vượt 4096 byte và chỉ chứa một JSON Device có ID không rỗng. Trường lạ hoặc tài liệu JSON thứ hai đều phải bị từ chối.


### Bài tập 2 — Giải thích

Vì sao không defer resp.Body.Close() ngay sau client.Do trước khi kiểm tra lỗi? Timeout có chứng minh server chưa ghi dữ liệu không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../037/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
_, err := Fetch(context.Background(), &http.Client{}, "http://example.test", "a", "token")
fmt.Println(err != nil)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
resp, err := client.Do(req)
defer resp.Body.Close()
if err != nil {
	return Device{}, err
}
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

type Device struct {
	ID string `json:"id"`
}
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("upstream status %d", e.Code) }

func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error) {
	panic("exercise not implemented")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"id":"d1"}`) }))
	defer srv.Close()
	d, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, srv.URL, "a/b", "secret")
	fmt.Println(d.ID, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = url.Parse
	_ = strings.TrimSpace
	_ = time.Second
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
