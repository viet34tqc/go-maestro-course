# Session 030 — Error contracts và HTTP mapping

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 029](../029/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Status` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một lỗi thường đi qua nhiều tầng trước khi tới handler. Mỗi tầng muốn thêm thông tin như tên thiết bị hoặc thao tác đang làm, nhưng bên gọi vẫn cần biết nguyên nhân gốc. Go hỗ trợ việc này bằng cách bọc lỗi với %w và kiểm tra bằng errors.Is.

Trong ví dụ đầu, cả hai chuỗi lỗi đều nhắc tới missing. Điểm khác nhau nằm ở việc lỗi gốc có còn được giữ trong chuỗi lỗi hay chỉ được chép thành văn bản.

## 3. Mental model

Một lỗi có thể giữ nguyên ý nghĩa khi đi qua nhiều layers nhưng đổi cách trình bày ở boundary. Domain nói việc gì thất bại, HTTP layer chọn status và response phù hợp cho client.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	missing := errors.New("missing")
	wrapped := fmt.Errorf("device a1: %w", missing)
	textOnly := fmt.Errorf("device a1: %v", missing)
	fmt.Println(errors.Is(wrapped, missing))
	fmt.Println(errors.Is(textOnly, missing))
}

// Output:
// true
// false
```

Biến missing là một giá trị lỗi cụ thể do errors.New tạo ra. Dòng tạo wrapped dùng %w nên giữ liên kết với giá trị đó; errors.Is tìm theo liên kết và trả true. Dòng tạo textOnly dùng %v nên chỉ đưa nội dung lỗi vào chuỗi, khiến phép kiểm tra thứ hai trả false.

Vì vậy, nội dung nhìn giống nhau chưa đủ để hai lỗi có cùng ý nghĩa đối với chương trình. Hàm Status của bài tập cần phân loại theo errors.Is, để lỗi vẫn được nhận ra sau khi tầng dưới thêm thông tin.

Ví dụ thứ hai: errors.New("missing") tạo một lỗi mới chứ không tự trở thành ErrMissing. Với errors.Join chứa cả ErrMissing và ErrConflict, errors.Is có thể nhận ra cả hai; Status phải xét theo thứ tự đã hứa, nên trường hợp đó trả 404.

## 5. Why & Trade-offs

Việc phân loại lỗi nên diễn ra ở tầng trả phản hồi HTTP hoặc gRPC. Các tầng bên trong giữ nguyên nguyên nhân bằng %w, còn handler quyết định mã công khai phù hợp. Không nên gửi nguyên lỗi nội bộ cho client, vì thông tin phục vụ debug có thể không phù hợp để công bố.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/blog/go1.13-errors)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Status(err error) int
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu err là nil, Status trả 200. Nếu errors.Is nhận ra ErrMissing, trả 404; nếu nhận ra ErrConflict, trả 409. Các lỗi còn lại trả 500.
- Việc nhận diện phải hoạt động cả khi lỗi đã được bọc hoặc gộp. Nếu cùng khớp hai loại, xét ErrMissing trước ErrConflict.
- Một lỗi mới chỉ có cùng nội dung missing không được xem là ErrMissing; trường hợp này vẫn phải trả 500.


#### Bài tập 2 — Giải thích

Vì sao fmt.Errorf("missing: %v", ErrMissing) khác %w? Lỗi chứa cả hai loại sẽ chọn status nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../030/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if err.Error() == "missing" {
	return 404
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")
var ErrConflict = errors.New("conflict")

func Status(err error) int { panic("exercise not implemented") }
func main()                { fmt.Println(Status(fmt.Errorf("lookup device: %w", ErrMissing))) }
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
func Status(err error)int
```

Trong Status, xử lý nil trước để trả 200 mà không truy cập nội dung của một lỗi không tồn tại. Tiếp theo dùng errors.Is với ErrMissing để trả 404, rồi với ErrConflict để trả 409. Nếu không khớp trường hợp nào, trả 500.

Thứ tự này là một phần của yêu cầu: errors.Join có thể tạo lỗi khớp cả hai loại, nhưng nhánh ErrMissing đứng trước nên 404 được chọn. Một errors.New mới có cùng chữ missing không phải ErrMissing, vì vậy vẫn phải đi tới nhánh 500.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b04
```

### Đáp án bài tập 2

%v chỉ định dạng lỗi thành chữ, còn %w giữ lỗi gốc để errors.Is đi tìm được. Khi lỗi chứa cả ErrMissing và ErrConflict, cả hai phép kiểm tra có thể đúng; Status chọn 404 vì xét ErrMissing trước.

Hãy kiểm tra lỗi gốc, lỗi được bọc, lỗi được gộp và một lỗi mới có cùng nội dung. Những trường hợp đó cho thấy việc so sánh err.Error() sẽ làm mất khác biệt mà API cần giữ.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

%w giữ lỗi gốc nên phép kiểm tra đầu đúng. %v chỉ tạo chuỗi mô tả, vì thế phép kiểm tra sau không nhận ra giá trị missing ban đầu.

### Đáp án tìm và sửa lỗi

Không gọi err.Error() trước khi biết err khác nil. Thay phép so chuỗi bằng errors.Is để lỗi bọc vẫn được nhận diện đúng. Test nên có nil, lỗi bọc ErrMissing và một lỗi mới cùng chữ missing để thấy ba trường hợp không bị đánh đồng.

Bạn có thể đối chiếu [bài học](../030/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session030

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrMissing = errors.New("missing")
var ErrConflict = errors.New("conflict")

func Status(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrMissing):
		return http.StatusNotFound
	case errors.Is(err, ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
func main() { fmt.Println(Status(fmt.Errorf("lookup device: %w", ErrMissing))) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{{nil, 200}, {ErrMissing, 404}, {fmt.Errorf("lookup: %w", ErrMissing), 404}, {errors.Join(errors.New("audit"), ErrConflict), 409}, {errors.New("missing"), 500}} {
		if got := Status(tc.err); got != tc.want {
			t.Fatalf("%v got %d want %d", tc.err, got, tc.want)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
