# Session 047 — Bài tập: Configuration defaults, validation và reload

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func ParseConfig(data []byte, env map[string]string) (Config, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Bộ đọc chỉ nhận JSON, tức một tập con cú pháp YAML; mặc định là dev, http://localhost:8080 và 2s. Biến môi trường được áp dụng sau file nên có quyền ghi đè.
- Từ chối trường lạ và tài liệu thứ hai. Môi trường phải hợp lệ, URL dùng được và timeout dương; riêng prod bắt buộc HTTPS.
- Chỉ công bố Config đã kiểm tra bằng bản sao qua atomic.Pointer. Nếu reload lỗi, snapshot hợp lệ trước đó phải giữ nguyên. YAML đầy đủ được xử lý ở phần tích hợp riêng.


### Bài tập 2 — Giải thích

Reload sửa Timeout trên struct dùng chung rồi mới sửa BaseURL: request có thể thấy tổ hợp nào? Vì sao atomic.Pointer chưa đủ nếu Config chứa map?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../047/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_TIMEOUT": "0s"})
fmt.Println(cfg.Timeout, err != nil)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
current.Timeout = parsed.Timeout
current.BaseURL = parsed.BaseURL
// Other goroutines read current concurrently to build upstream requests.
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Config struct {
	Environment string
	BaseURL     string
	Timeout     time.Duration
}
type Snapshot struct{ current atomic.Pointer[Config] }

func (s *Snapshot) Store(c Config) { copy := c; s.current.Store(&copy) }
func (s *Snapshot) Load() (Config, bool) {
	p := s.current.Load()
	if p == nil {
		return Config{}, false
	}
	return *p, true
}

func ParseConfig(data []byte, env map[string]string) (Config, error) {
	panic("exercise not implemented")
}

func main() {
	cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "test"})
	var snapshots Snapshot
	if err == nil {
		snapshots.Store(cfg)
	}
	current, _ := snapshots.Load()
	fmt.Println(current.Environment, current.Timeout, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = url.Parse
	_ = strings.TrimSpace
	_ = atomic.Int64{}
	_ = time.Second
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
