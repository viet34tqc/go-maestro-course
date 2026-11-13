# Session 051 — Lời giải: Developer experience và documentation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Run(args []string,out io.Writer)error
```

Run trước hết kiểm tra out khác nil và args có đúng hai phần, trong đó phần đầu là check. Bỏ khoảng trắng ngoài NAME rồi từ chối nếu tên còn rỗng. Đặt tất cả các kiểm tra này trước Fprintf để tham số sai không tạo ra dòng output dở dang.

Khi hợp lệ, ghi đúng một dòng checked NAME rồi trả lỗi do Fprintf nhận được. Đừng thay lỗi đó bằng nil hoặc một lỗi mới làm mất nguyên nhân; test cần errors.Is vẫn nhận ra lỗi writer. Main mới là nơi có thể quyết định mã thoát cho chương trình.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b13
```

## Đáp án bài tập 2

Run nên trả error khi argument sai, để bên gọi quyết định hiển thị lỗi hay dừng chương trình. os.Exit bỏ qua defer và dừng toàn tiến trình, nên đặt nó trong Run có thể làm cả phiên test kết thúc.

Lệnh go test ./... lấy phạm vi từ module và thư mục đang đứng, nên chạy ở repo root có thể kiểm tra nhầm nơi hoặc không tìm thấy module của bài. Hướng dẫn cần chỉ rõ thư mục chứa go.mod của session và lệnh kiểm tra bài làm trong thư mục ấy. Nhờ vậy người học biết mình đang kiểm tra đúng implementation, thay vì chạy tests của một project khác.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
checked edge-1
<nil>
```

run ghi một dòng checked edge-1 vào buffer và không gặp lỗi. Main in nội dung buffer trước rồi mới in giá trị lỗi nil.

## Đáp án tìm và sửa lỗi

Fprintln có thể trả lỗi nhưng đoạn sai bỏ qua kết quả đó và luôn báo thành công. Giữ lỗi do thao tác ghi trả về rồi chuyển lên bên gọi. Test dùng writer giả trả một lỗi riêng và kiểm tra errors.Is vẫn nhận ra lỗi ấy.

Bạn có thể đối chiếu [bài học](../051/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session051

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func Run(args []string, out io.Writer) error {
	if out == nil {
		return errors.New("missing output")
	}
	if len(args) != 2 || args[0] != "check" {
		return errors.New("usage: tool check NAME")
	}
	name := strings.TrimSpace(args[1])
	if name == "" {
		return errors.New("NAME cannot be empty")
	}
	_, err := fmt.Fprintf(out, "checked %s\n", name)
	return err
}
func main() {
	if err := Run([]string{"check", "reporting"}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"bytes"
	"errors"
	"testing"
)

type brokenWriter struct{ err error }

func (w brokenWriter) Write([]byte) (int, error) { return 0, w.err }
func TestRun(t *testing.T) {
	var b bytes.Buffer
	if err := Run([]string{"check", " reporting "}, &b); err != nil || b.String() != "checked reporting\n" {
		t.Fatalf("%q %v", b.String(), err)
	}
	for _, args := range [][]string{nil, {"check"}, {"help", "x"}, {"check", " "}, {"check", "a", "extra"}} {
		b.Reset()
		if err := Run(args, &b); err == nil || b.Len() != 0 {
			t.Fatalf("invalid %v wrote %q", args, b.String())
		}
	}
	sentinel := errors.New("disk full")
	if err := Run([]string{"check", "x"}, brokenWriter{sentinel}); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if err := Run([]string{"check", "x"}, nil); err == nil {
		t.Fatal("nil output")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
