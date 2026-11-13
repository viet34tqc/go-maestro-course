# Session 048 — Lời giải: Debugging, slog và diagnostic workflow

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func IncidentSummary(input io.Reader) (Summary, error)
```

Tạo Scanner với buffer và giới hạn token 64KiB. Với mỗi dòng, decode JSON vào các trường level và duration_ms. Nếu JSON sai hoặc duration_ms âm, trả Summary rỗng cùng lỗi thay vì kết quả một phần có vẻ thành công.

Mỗi bản ghi hợp lệ tăng Requests; chỉ level bằng ERROR mới tăng Errors. So sánh duration_ms với MaxMillis để giữ giá trị lớn nhất, không cộng các thời gian lại. Sau vòng lặp, kiểm tra scanner.Err và trả lỗi nếu có. Stream rỗng là trường hợp hợp lệ có các bộ đếm bằng 0; không đưa nguyên log hoặc token riêng tư vào thông báo lỗi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b23
```

## Đáp án bài tập 2

Coverage 100% chỉ có nghĩa các dòng được tính đã chạy qua, không chứng minh những lần truy cập đồng thời được bảo vệ đúng. Vì thế test có thể đạt coverage cao nhưng -race vẫn phát hiện lỗi; hai kết quả này không mâu thuẫn.

CPU profile chủ yếu phản ánh lúc CPU đang làm việc. Nếu request dành phần lớn thời gian chờ DB, hãy xem goroutine, số liệu chờ kết nối trong pool và dấu vết thời gian request. Chọn công cụ theo loại chờ giúp tránh tối ưu một đoạn code không gây ra phần chậm chính.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `1 1 0 <nil>`.

Dòng JSON là một bản ghi hợp lệ nên Requests tăng một. Level ERROR làm Errors tăng một, còn duration_ms bằng 0 nên MaxMillis vẫn là 0.

## Đáp án tìm và sửa lỗi

Sau vòng scanner.Scan, trả scanner.Err nếu khác nil trước khi báo kết quả đếm. Nếu thiếu bước này, lỗi reader hoặc dòng vượt giới hạn sẽ trông như dữ liệu đã đọc xong. Test một reader trả lỗi giữa chừng và một dòng quá dài để bảo vệ cả hai trường hợp.

Bạn có thể đối chiếu [bài học](../048/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session048

go 1.25.0
```

### `main.go`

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
	var summary Summary
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 64*1024)
	for scanner.Scan() {
		var record struct {
			Level  string `json:"level"`
			Millis int64  `json:"duration_ms"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return Summary{}, fmt.Errorf("log decode: %w", err)
		}
		if record.Millis < 0 {
			return Summary{}, errors.New("negative duration")
		}
		summary.Requests++
		if record.Level == "ERROR" {
			summary.Errors++
		}
		if record.Millis > summary.MaxMillis {
			summary.MaxMillis = record.Millis
		}
	}
	if err := scanner.Err(); err != nil {
		return Summary{}, err
	}
	return summary, nil
}

func main() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("request", "duration_ms", int64(12))
	logger.Error("request", "duration_ms", int64(45))
	summary, err := IncidentSummary(&output)
	fmt.Println(summary, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	s, err := IncidentSummary(strings.NewReader("{\"level\":\"INFO\",\"duration_ms\":5}\n{\"level\":\"ERROR\",\"duration_ms\":12}\n"))
	if s != (Summary{2, 1, 12}) || err != nil {
		t.Fatal(s, err)
	}
	for _, raw := range []string{"{", `{"duration_ms":-1}`, strings.Repeat("x", 70000)} {
		if _, err := IncidentSummary(strings.NewReader(raw)); err == nil {
			t.Fatal("wanted parse/size error")
		}
	}
	s, err = IncidentSummary(strings.NewReader(""))
	if s != (Summary{}) || err != nil {
		t.Fatal(s, err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
