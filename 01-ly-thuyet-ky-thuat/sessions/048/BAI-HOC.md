# Session 048 — Debugging, slog và diagnostic workflow

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 038](../038/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `IncidentSummary` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi điều tra request chậm, cần chọn công cụ theo câu hỏi đang hỏi. slog tạo log có cấu trúc; Delve cho phép dừng để xem biến; coverage cho biết dòng mã nào đã chạy qua; race detector tìm truy cập bộ nhớ thiếu đồng bộ. Profile lại giúp xem thời gian hoặc tài nguyên đang tập trung ở đâu.

Lab xử lý log ngoại tuyến, nghĩa là đọc dữ liệu đã có thay vì theo dõi service đang chạy. Ví dụ đầu dùng Scanner để đếm dòng ERROR và nhắc rằng việc đọc từng dòng cũng có thể thất bại.

## 3. Mental model

Debugging bắt đầu bằng một giả thuyết có thể bị bác bỏ. Log và debugger giúp nhìn state ở những điểm quyết định; thêm càng nhiều log chưa chắc làm bằng chứng rõ hơn.

## 4. Worked examples

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(strings.NewReader("INFO\nERROR\n"))
	count := 0
	for scanner.Scan() {
		if scanner.Text() == "ERROR" {
			count++
		}
	}
	fmt.Println(count, scanner.Err())
}

// Output:
// 1 <nil>
```

Scanner đọc lần lượt INFO rồi ERROR từ reader. Chỉ dòng có nội dung ERROR làm count tăng, nên kết quả đếm là 1. Sau vòng lặp, scanner.Err trả nil vì reader kết thúc bình thường, tạo dòng 1 <nil>.

Scan trả false không chỉ khi hết dữ liệu mà còn khi có lỗi đọc hoặc dòng quá dài. Vì vậy bước xét Err là một phần bắt buộc để biết kết quả đã đầy đủ. Lab áp dụng nguyên tắc này rồi decode từng dòng JSON để đếm request, lỗi và thời gian lớn nhất.

Ví dụ thứ hai: Hai log có duration_ms lần lượt 12 và 45 cho MaxMillis bằng 45, không phải 57. Mỗi bản ghi hợp lệ tăng Requests theo schema của lab; một dòng log hệ thống bất kỳ không tự có nghĩa là một request. Cần kiểm tra định dạng nguồn trước khi áp dụng bộ phân tích cho dữ liệu khác.

## 5. Why & Trade-offs

Khi đọc stream, luôn xem lỗi kết thúc trước khi coi số liệu tổng hợp là đầy đủ. Không đưa nguyên log vào lỗi công khai vì nó có thể chứa token hoặc dữ liệu riêng tư. Nếu request đang chờ DB, hãy quan sát chờ đợi và kết nối thay vì chỉ tìm một hàm tốn CPU.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/doc/diagnostics)
- [Tài liệu chính thức 2](https://go.dev/doc/articles/race_detector)
- [Tài liệu chính thức 3](https://pkg.go.dev/log/slog)
- [Tài liệu chính thức 4](https://github.com/go-delve/delve/tree/master/Documentation)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func IncidentSummary(input io.Reader) (Summary, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Đọc stream JSON từng dòng bằng Scanner với giới hạn token 64KiB. Với các bản ghi hợp lệ, tính Requests, số level ERROR và duration_ms lớn nhất.
- Nếu JSON sai, duration_ms âm hoặc reader lỗi thì trả error thay vì báo thành công với dữ liệu thiếu. Stream rỗng vẫn hợp lệ với các bộ đếm bằng 0.
- Không đưa nguyên log hoặc token vào thông báo lỗi. Cách đếm Requests chỉ áp dụng cho schema của bài, không mặc định đúng với mọi log thực tế.


#### Bài tập 2 — Giải thích

Coverage 100% mà test -race vẫn lỗi có mâu thuẫn không? Nếu CPU profile ít dữ liệu khi request chờ DB, cần xem gì tiếp?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../048/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
s, err := IncidentSummary(strings.NewReader(`{"level":"ERROR","duration_ms":0}`))
fmt.Println(s.Requests, s.Errors, s.MaxMillis, err)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
scanner := bufio.NewScanner(input)
for scanner.Scan() {
	count++
}
return count, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func IncidentSummary(input io.Reader) (Summary, error)
```

Tạo Scanner với buffer và giới hạn token 64KiB. Với mỗi dòng, decode JSON vào các trường level và duration_ms. Nếu JSON sai hoặc duration_ms âm, trả Summary rỗng cùng lỗi thay vì kết quả một phần có vẻ thành công.

Mỗi bản ghi hợp lệ tăng Requests; chỉ level bằng ERROR mới tăng Errors. So sánh duration_ms với MaxMillis để giữ giá trị lớn nhất, không cộng các thời gian lại. Sau vòng lặp, kiểm tra scanner.Err và trả lỗi nếu có. Stream rỗng là trường hợp hợp lệ có các bộ đếm bằng 0; không đưa nguyên log hoặc token riêng tư vào thông báo lỗi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b23
```

### Đáp án bài tập 2

Coverage 100% chỉ có nghĩa các dòng được tính đã chạy qua, không chứng minh những lần truy cập đồng thời được bảo vệ đúng. Vì thế test có thể đạt coverage cao nhưng -race vẫn phát hiện lỗi; hai kết quả này không mâu thuẫn.

CPU profile chủ yếu phản ánh lúc CPU đang làm việc. Nếu request dành phần lớn thời gian chờ DB, hãy xem goroutine, số liệu chờ kết nối trong pool và dấu vết thời gian request. Chọn công cụ theo loại chờ giúp tránh tối ưu một đoạn code không gây ra phần chậm chính.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `1 1 0 <nil>`.

Dòng JSON là một bản ghi hợp lệ nên Requests tăng một. Level ERROR làm Errors tăng một, còn duration_ms bằng 0 nên MaxMillis vẫn là 0.

### Đáp án tìm và sửa lỗi

Sau vòng scanner.Scan, trả scanner.Err nếu khác nil trước khi báo kết quả đếm. Nếu thiếu bước này, lỗi reader hoặc dòng vượt giới hạn sẽ trông như dữ liệu đã đọc xong. Test một reader trả lỗi giữa chừng và một dòng quá dài để bảo vệ cả hai trường hợp.

Bạn có thể đối chiếu [bài học](../048/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session048

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
