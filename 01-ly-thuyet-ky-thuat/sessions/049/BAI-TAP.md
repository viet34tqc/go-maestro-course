# Session 049 — Bài tập: Health và observability

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Probe(h *Health, kind string) int
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu Health là nil, Probe trả 503. Khi object tồn tại, live trả 200; startup chỉ trả 200 sau khi Started đã đúng.
- Readiness trả 200 khi Started và Ready đều đúng, còn Draining sai. Nếu thiếu điều kiện nào, ready trả 503.
- Kind không được nhận diện trả 404. Không tự đổi liveness thành thất bại chỉ vì một dependency bị mất kết nối.


### Bài tập 2 — Giải thích

DB mất kết nối có nên làm liveness thất bại không? Vì sao lúc drain readiness false nhưng startup vẫn true?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../049/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if !databaseOK {
	return http.StatusServiceUnavailable
} // mọi loại probe
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Health struct {
	Started  atomic.Bool
	Ready    atomic.Bool
	Draining atomic.Bool
}

func Probe(h *Health, kind string) int { panic("exercise not implemented") }
func (h *Health) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := Probe(h, r.URL.Query().Get("kind"))
	w.WriteHeader(code)
	fmt.Fprintln(w, http.StatusText(code))
}
func main() {
	h := &Health{}
	h.Started.Store(true)
	h.Ready.Store(true)
	fmt.Println(Probe(h, "live"), Probe(h, "ready"))
	h.Draining.Store(true)
	fmt.Println(Probe(h, "ready"))
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
