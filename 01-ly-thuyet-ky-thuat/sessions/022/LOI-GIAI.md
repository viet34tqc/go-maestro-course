# Session 022 — Lời giải: io.Reader, io.Writer và streaming

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

CopyBounded kiểm tra src, dst và max trước khi bắt đầu, rồi dùng io.Copy với io.LimitReader để chỉ ghi phần tối đa max byte. io.Copy xử lý các lần đọc từng phần và việc ghi thiếu; nếu nó trả lỗi, hàm trả ngay số byte đã ghi và lỗi ấy. Phần đầu ra đã có không bị tự xóa.

Nếu bước copy không lỗi, hàm dùng io.CopyN vào io.Discard để đọc thử một byte. Có byte đọc thêm thì trả ErrTooLarge; không có byte và gặp EOF thì nguồn đã hết trong giới hạn. Nếu không có byte nhưng gặp lỗi đọc khác, hàm giữ lỗi đó thay vì gọi nó là EOF. Cách chia hai bước tránh phải tính max+1 và không đưa byte vượt giới hạn vào dst.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
	if dst == nil || src == nil || max < 0 {
		return 0, fmt.Errorf("invalid copy argument")
	}
	n, err := io.Copy(dst, io.LimitReader(src, max))
	if err != nil {
		return n, err
	}
	extra, err := io.CopyN(io.Discard, src, 1)
	if extra > 0 {
		return n, ErrTooLarge
	}
	if err != nil && err != io.EOF {
		return n, err
	}
	return n, nil
}
```

## Đáp án bài tập 2

Writer như socket không có thao tác chung để thu lại các byte đã gửi. Vì vậy vừa ghi trực tiếp từng phần vừa hứa không thay đổi đầu ra khi input quá lớn là hai yêu cầu không thể bảo đảm với mọi Writer. Bạn cần một nơi giữ tạm hoặc nơi có khả năng giao dịch nếu muốn chỉ xuất khi toàn bộ dữ liệu đã được chấp nhận.

Đọc thêm một byte giúp phân biệt đúng giới hạn với vượt giới hạn, nhưng làm vị trí nguồn tiến thêm. Nó không giải quyết việc nguồn đọc chậm hoặc không phản hồi: io.Reader không có context trong chữ ký. Cơ chế hủy hoặc deadline phải do tài nguyên bên dưới và bên quản lý nó hỗ trợ.


## Đáp án bài tập 3 (đoán kết quả)

Ba dòng được in là `2 ab <nil>`, `1 c <nil>` và `0 true`. Lần Read đầu điền đầy buffer hai byte bằng ab. Lần tiếp chỉ còn c nên trả n=1; chương trình phải đọc buf[:n] để không in phần byte cũ còn trong buffer.

Đây là cách strings.Reader báo hết dữ liệu: sau khi trả c với nil error, lần gọi kế tiếp mới trả 0,io.EOF. Một io.Reader khác được phép trả byte cuối cùng cùng io.EOF, nên không lấy riêng trình tự của ví dụ này làm quy tắc bắt buộc cho mọi reader.

## Đáp án bài tập 4 (tìm lỗi)

Đoạn sai kiểm tra err trước khi ghi nên sẽ bỏ mất n byte hợp lệ nếu Read trả dữ liệu cùng io.EOF hoặc một lỗi riêng. Nó còn chỉ đọc một lần, nên nguồn dài hơn buffer sẽ không được copy hết. Bước Write cũng chưa kiểm tra trường hợp ghi ít hơn n byte.

Với công việc copy toàn bộ, io.Copy đã xử lý các lần đọc từng phần và ghi thiếu. Nếu tự viết vòng lặp, bạn phải xử lý n byte trước err, kiểm tra số byte ghi được rồi mới quyết định đọc tiếp hay dừng. Với nguồn không đáng tin có giới hạn kích thước, hãy dùng CopyBounded thay vì copy không giới hạn.

Một cách sửa cụ thể là:

```go
func copyAll(dst io.Writer, r io.Reader) (int64, error) {
    return io.Copy(dst, r)
}
// For an untrusted input with a size limit, call CopyBounded instead.
// io.Copy handles partial reads and writes; caller retains Close ownership.
```

Bạn có thể chạy các test trong phần tests của [bài học](../022/BAI-HOC.md) để đối chiếu kết quả.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session022

go 1.25.0
```

### `reference.go`

```go
// Package a24 demonstrates io.Reader, io.Writer và bounded streaming.
package a24

import (
	"errors"
	"fmt"
	"io"
)

var ErrTooLarge = errors.New("input exceeds limit")

func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
	if dst == nil || src == nil || max < 0 {
		return 0, fmt.Errorf("invalid copy argument")
	}
	n, err := io.Copy(dst, io.LimitReader(src, max))
	if err != nil {
		return n, err
	}
	extra, err := io.CopyN(io.Discard, src, 1)
	if extra > 0 {
		return n, ErrTooLarge
	}
	if err != nil && err != io.EOF {
		return n, err
	}
	return n, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a24

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type finalReader struct {
	done bool
	err  error
}

func (r *finalReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	copy(p, "x")
	return 1, r.err
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestBounded(t *testing.T) {
	for _, tc := range []struct {
		input string
		max   int64
		out   string
		large bool
	}{{"abc", 3, "abc", false}, {"abcd", 3, "abc", true}, {"", 0, "", false}, {"x", 0, "", true}, {"ab", 3, "ab", false}} {
		var dst bytes.Buffer
		n, err := CopyBounded(&dst, strings.NewReader(tc.input), tc.max)
		if n != int64(len(tc.out)) || dst.String() != tc.out || errors.Is(err, ErrTooLarge) != tc.large || (err != nil && !tc.large) {
			t.Fatal(tc, n, err, dst.String())
		}
	}
	var dst bytes.Buffer
	n, err := CopyBounded(&dst, &finalReader{err: io.EOF}, 4)
	if n != 1 || err != nil || dst.String() != "x" {
		t.Fatal(n, err, dst.String())
	}
	boom := errors.New("read failed")
	dst.Reset()
	n, err = CopyBounded(&dst, &finalReader{err: boom}, 4)
	if n != 1 || !errors.Is(err, boom) {
		t.Fatal(n, err)
	}
	if _, err := CopyBounded(shortWriter{}, strings.NewReader("xx"), 4); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if _, err := CopyBounded(io.Discard, strings.NewReader(""), -1); err == nil {
		t.Fatal("negative accepted")
	}
	if _, err := CopyBounded(nil, strings.NewReader(""), 1); err == nil {
		t.Fatal("nil accepted")
	}
	if _, err := CopyBounded(io.Discard, nil, 1); err == nil {
		t.Fatal("nil reader accepted")
	}
}

func Example() {
	var dst bytes.Buffer
	n, err := CopyBounded(&dst, strings.NewReader("abcdef"), 3)
	fmt.Println(n, dst.String(), errors.Is(err, ErrTooLarge))
	// Output:
	// 3 abc true
}

type countedReader struct {
	r                *strings.Reader
	consumed, closes int
}

func (r *countedReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.consumed += n
	return n, err
}
func (r *countedReader) Close() error { r.closes++; return nil }

type failedWriter struct {
	err    error
	closes int
}

func (w *failedWriter) Write(p []byte) (int, error) { return 0, w.err }
func (w *failedWriter) Close() error                { w.closes++; return nil }
func TestBoundedConsumptionAndOwnership(t *testing.T) {
	r := &countedReader{r: strings.NewReader("abcdefgh")}
	var out bytes.Buffer
	n, err := CopyBounded(&out, r, 3)
	if n != 3 || !errors.Is(err, ErrTooLarge) || r.consumed != 4 || r.closes != 0 {
		t.Fatal(n, err, r)
	}
	failure := errors.New("disk full")
	w := &failedWriter{err: failure}
	r = &countedReader{r: strings.NewReader("abcdefgh")}
	n, err = CopyBounded(w, r, 3)
	if n != 0 || !errors.Is(err, failure) || w.closes != 0 || r.closes != 0 || r.consumed > 3 {
		t.Fatal(n, err, w, r)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
