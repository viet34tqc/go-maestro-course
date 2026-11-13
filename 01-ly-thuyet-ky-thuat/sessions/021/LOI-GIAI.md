# Session 021 — Lời giải: Deferred cleanup

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Process trước hết từ chối reader nil vì không có tài nguyên hợp lệ để xử lý. Khi đã nhận reader, nó đăng ký một defer gọi Close và ghép lỗi đóng vào kết quả err bằng errors.Join. Nhờ đặt defer trước các kiểm tra còn lại, ngay cả use nil cũng vẫn dẫn tới việc đóng reader đúng một lần.

Hàm dùng io.ReadAll để đọc toàn bộ dữ liệu; nếu đọc lỗi thì trả lỗi đó và không gọi use. Khi đọc thành công, hàm gọi use với dữ liệu đã đọc rồi trả kết quả của use. Trước khi mỗi đường return hoàn tất, defer vẫn chạy để bổ sung lỗi Close nếu có.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Process(r io.ReadCloser, use func([]byte) error) (err error) {
	if r == nil {
		return errors.New("reader required")
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if use == nil {
		return errors.New("consumer required")
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return use(b)
}
```

## Đáp án bài tập 2

Defer gắn với lần gọi hàm đang chứa nó, không gắn với khối vòng lặp. Vì vậy một vòng lặp có thể giữ nhiều tài nguyên đến cuối hàm nếu mỗi lượt chỉ đăng ký Close. Tách thành hàm phụ hoặc đóng rõ ở từng lượt giúp giới hạn số tài nguyên còn mở.

Đối số của deferred call được tính lúc đăng ký; closure lại có thể đọc biến khi nó thực sự chạy. Process dùng đặc điểm thứ hai để thêm lỗi Close vào err cuối cùng. Không nên để lỗi Close luôn ghi đè lỗi chính, vì errors.Join giữ được cả hai nguyên nhân cho bên gọi.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session021

go 1.25.0
```

### `reference.go`

```go
package a14

import (
	"errors"
	"io"
)

func Process(r io.ReadCloser, use func([]byte) error) (err error) {
	if r == nil {
		return errors.New("reader required")
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if use == nil {
		return errors.New("consumer required")
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return use(b)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a14

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

var errUse = errors.New("use")
var errClose = errors.New("close")
var errInput = errors.New("input")

type resource struct {
	reader   io.Reader
	closes   int
	closeErr error
}

func (r *resource) Read(p []byte) (int, error) { return r.reader.Read(p) }
func (r *resource) Close() error               { r.closes++; return r.closeErr }

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errInput }
func TestCleanup(t *testing.T) {
	r := &resource{reader: strings.NewReader("ok")}
	err := Process(r, func(b []byte) error {
		if string(b) != "ok" {
			t.Fatal(string(b))
		}
		return nil
	})
	if err != nil || r.closes != 1 {
		t.Fatal(err, r.closes)
	}
	r = &resource{reader: strings.NewReader("x"), closeErr: errClose}
	err = Process(r, func([]byte) error { return errUse })
	if !errors.Is(err, errUse) || !errors.Is(err, errClose) || r.closes != 1 {
		t.Fatal(err, r.closes)
	}
	r = &resource{reader: brokenReader{}}
	called := false
	err = Process(r, func([]byte) error { called = true; return nil })
	if !errors.Is(err, errInput) || called || r.closes != 1 {
		t.Fatal(err, called)
	}
	r = &resource{reader: strings.NewReader("")}
	if err := Process(r, nil); err == nil || r.closes != 1 {
		t.Fatal(err)
	}
}

func Example() {
	err := Process(io.NopCloser(strings.NewReader("ok")), func(b []byte) error { fmt.Println(string(b)); return nil })
	fmt.Println(err)
	// Output:
	// ok
	// <nil>
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
