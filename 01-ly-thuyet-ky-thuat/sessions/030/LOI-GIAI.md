# Session 030 — Lời giải: Error contracts và HTTP mapping

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Status(err error)int
```

Trong Status, xử lý nil trước để trả 200 mà không truy cập nội dung của một lỗi không tồn tại. Tiếp theo dùng errors.Is với ErrMissing để trả 404, rồi với ErrConflict để trả 409. Nếu không khớp trường hợp nào, trả 500.

Thứ tự này là một phần của yêu cầu: errors.Join có thể tạo lỗi khớp cả hai loại, nhưng nhánh ErrMissing đứng trước nên 404 được chọn. Một errors.New mới có cùng chữ missing không phải ErrMissing, vì vậy vẫn phải đi tới nhánh 500.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b04
```

## Đáp án bài tập 2

%v chỉ định dạng lỗi thành chữ, còn %w giữ lỗi gốc để errors.Is đi tìm được. Khi lỗi chứa cả ErrMissing và ErrConflict, cả hai phép kiểm tra có thể đúng; Status chọn 404 vì xét ErrMissing trước.

Hãy kiểm tra lỗi gốc, lỗi được bọc, lỗi được gộp và một lỗi mới có cùng nội dung. Những trường hợp đó cho thấy việc so sánh err.Error() sẽ làm mất khác biệt mà API cần giữ.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

%w giữ lỗi gốc nên phép kiểm tra đầu đúng. %v chỉ tạo chuỗi mô tả, vì thế phép kiểm tra sau không nhận ra giá trị missing ban đầu.

## Đáp án tìm và sửa lỗi

Không gọi err.Error() trước khi biết err khác nil. Thay phép so chuỗi bằng errors.Is để lỗi bọc vẫn được nhận diện đúng. Test nên có nil, lỗi bọc ErrMissing và một lỗi mới cùng chữ missing để thấy ba trường hợp không bị đánh đồng.

Bạn có thể đối chiếu [bài học](../030/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session030

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
