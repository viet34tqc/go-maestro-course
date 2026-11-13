# Session 036 — Bài tập: HTTP server, middleware và streaming

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func NewHandler() http.Handler
```

Hãy giữ các hành vi sau khi triển khai:

- POST tới route đã định phải trả 201 và JSON có tenant/name. Từ chối tên rỗng, trường lạ, JSON thứ hai phía sau và body lớn hơn 1024 byte.
- Theo quy tắc đơn giản của bài, Content-Type phải đúng application/json; khác thì trả 415. Sai phương thức trả 405, sai đường dẫn trả 404.
- GET /events phải gửi hai bản ghi NDJSON, mỗi bản một dòng, và flush dữ liệu. Middleware vẫn phải gắn header X-Course cho phản hồi.


### Bài tập 2 — Giải thích

Nếu đã ghi body rồi mới gọi WriteHeader(400), client nhận mã nào? Khi đang gửi stream, có thể đổi mã HTTP giữa chừng không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../036/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
r := httptest.NewRequest("GET", "/tenants/a/echo", nil)
w := httptest.NewRecorder()
NewHandler().ServeHTTP(w, r)
fmt.Println(w.Code, w.Header().Get("X-Course"))
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
_ = json.NewEncoder(w).Encode(map[string]string{"result": "created"})
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func NewHandler() http.Handler {
	panic("exercise not implemented")
}

func main() {
	r := httptest.NewRequest("POST", "/tenants/demo/echo", strings.NewReader(`{"name":"Go"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
}

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = strings.TrimSpace
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
