# Session 048 — Bài tập: Debugging, slog và diagnostic workflow

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func IncidentSummary(input io.Reader) (Summary, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Đọc stream JSON từng dòng bằng Scanner với giới hạn token 64KiB. Với các bản ghi hợp lệ, tính Requests, số level ERROR và duration_ms lớn nhất.
- Nếu JSON sai, duration_ms âm hoặc reader lỗi thì trả error thay vì báo thành công với dữ liệu thiếu. Stream rỗng vẫn hợp lệ với các bộ đếm bằng 0.
- Không đưa nguyên log hoặc token vào thông báo lỗi. Cách đếm Requests chỉ áp dụng cho schema của bài, không mặc định đúng với mọi log thực tế.


### Bài tập 2 — Giải thích

Coverage 100% mà test -race vẫn lỗi có mâu thuẫn không? Nếu CPU profile ít dữ liệu khi request chờ DB, cần xem gì tiếp?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../048/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
s, err := IncidentSummary(strings.NewReader(`{"level":"ERROR","duration_ms":0}`))
fmt.Println(s.Requests, s.Errors, s.MaxMillis, err)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
scanner := bufio.NewScanner(input)
for scanner.Scan() {
	count++
}
return count, nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
)

type Summary struct {
	Requests, Errors int
	MaxMillis        int64
}

func IncidentSummary(input io.Reader) (Summary, error) {
	panic("exercise not implemented")
}

func main() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("request", "duration_ms", int64(12))
	logger.Error("request", "duration_ms", int64(45))
	summary, err := IncidentSummary(&output)
	fmt.Println(summary, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = bytes.Buffer{}
	_ = bufio.NewScanner
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = slog.Default
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
