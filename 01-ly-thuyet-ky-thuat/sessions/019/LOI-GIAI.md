# Session 019 — Lời giải: Delegation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Read gọi r.inner.Read đúng một lần để công việc đọc vẫn do reader bên trong thực hiện. Sau khi nhận n và err, nó cộng n vào r.bytes ngay, không phụ thuộc err có nil hay không. Cuối cùng, nó trả nguyên hai giá trị để không làm thay đổi ý nghĩa kết quả đọc.

NewCountingReader trong mã đầy đủ từ chối interface nil vì không có reader nào để gọi. Một interface khác nil nhưng chứa con trỏ nil thuộc kiểu cụ thể nằm ngoài yêu cầu hỗ trợ của bài. Bytes chỉ đọc tổng đã tích lũy; một lần Read trả 0,io.EOF không làm giảm hay xóa tổng ấy.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (r *CountingReader) Read(p []byte) (int, error) {
	n, err := r.inner.Read(p)
	r.bytes += n
	return n, err
}
```

## Đáp án bài tập 2

Nếu nhúng io.Reader, chỉ các phương thức của interface ấy được đưa ra ngoài; trong trường hợp này đó là Read. Nhưng nếu nhúng kiểu cụ thể có thêm WriteTo, lớp bọc có thể vô tình đáp ứng io.WriterTo và io.Copy sẽ gọi đường đó, bỏ qua Read đếm byte. Trường có tên giúp bạn chủ động viết các lời gọi được phép đi qua lớp bọc.

EOF chỉ cho biết không còn dữ liệu để đọc, không có nghĩa tổng dữ liệu trước đó biến mất. Vì vậy bộ đếm giữ nguyên khi n=0 và vẫn cộng khi n>0 dù có lỗi. Nếu cần reset, nên có thao tác reset với quy tắc riêng, không gắn ngầm vào EOF.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session019

go 1.25.0
```

### `reference.go`

```go
package a11

import (
	"errors"
	"io"
)

type CountingReader struct {
	inner io.Reader
	bytes int
}

func (r *CountingReader) Bytes() int { return r.bytes }

func NewCountingReader(inner io.Reader) (*CountingReader, error) {
	if inner == nil {
		return nil, errors.New("reader required")
	}
	return &CountingReader{inner: inner}, nil
}
func (r *CountingReader) Read(p []byte) (int, error) {
	n, err := r.inner.Read(p)
	r.bytes += n
	return n, err
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a11

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestDelegation(t *testing.T) {
	r, err := NewCountingReader(strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil || string(b) != "abc" || r.Bytes() != 3 {
		t.Fatal(string(b), r.Bytes(), err)
	}
	p := make([]byte, 1)
	if n, err := r.Read(p); n != 0 || err != io.EOF || r.Bytes() != 3 {
		t.Fatal(n, err)
	}
	if _, err := NewCountingReader(nil); err == nil {
		t.Fatal("nil reader")
	}
	s := &partialReader{}
	c, _ := NewCountingReader(s)
	n, err := c.Read(p)
	if n != 1 || !errors.Is(err, errRead) || c.Bytes() != 1 {
		t.Fatal(n, err)
	}
}

var errRead = errors.New("partial")

type partialReader struct{}

func (*partialReader) Read(p []byte) (int, error) { p[0] = 'x'; return 1, errRead }

func Example() {
	r, _ := NewCountingReader(strings.NewReader("abc"))
	_, _ = io.ReadAll(r)
	fmt.Println(r.Bytes())
	// Output:
	// 3
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
