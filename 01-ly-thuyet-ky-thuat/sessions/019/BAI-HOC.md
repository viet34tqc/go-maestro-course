# Session 019 — Delegation

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách viết lớp bọc reader đếm đủ byte, kể cả khi Read trả dữ liệu cùng lỗi.

## 2. Fundamental concepts

Delegation, hay ủy quyền, nghĩa là một đối tượng gọi thành phần bên trong để làm công việc chính. Decorator là lớp bọc thêm một việc trước hoặc sau lời gọi ấy, trong khi vẫn giữ cách dùng quen thuộc. CountingReader dùng cách này để đọc qua io.Reader bên trong và đếm tổng số byte đã đi qua nó.

Quy tắc quan trọng của io.Reader là một lần Read có thể trả cả dữ liệu lẫn lỗi. n cho biết bao nhiêu byte trong buffer vừa được điền, còn err báo tình trạng sau phần dữ liệu ấy. Vì vậy, gặp err khác nil không cho phép bạn bỏ qua n byte đã đọc được; bộ đếm phải ghi nhận chúng trước khi trả kết quả cho bên gọi.

Reader nhỏ dưới đây cố ý trả hai byte ok cùng io.EOF, là dấu hiệu đã hết dữ liệu. Chương trình không coi EOF là lý do bỏ hai byte ấy mà vẫn cộng chúng vào total. Đây là một chương trình độc lập để bạn thấy rõ hai kết quả của Read có thể cùng có ý nghĩa.

## 3. Mental model

Delegation giống một người nhận yêu cầu rồi chuyển phần việc chuyên môn cho dependency. Giá trị của lớp bọc nằm ở policy hoặc boundary mà nó giữ; nếu chỉ chuyển tiếp mọi thứ, hãy cân nhắc có cần lớp ấy không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"io"
)

type LastReader struct{}

func (LastReader) Read(p []byte) (int, error) { return copy(p, "ok"), io.EOF }

func main() {
	var r io.Reader = LastReader{}
	buf := make([]byte, 8)
	n, err := r.Read(buf)
	total := n
	fmt.Println(string(buf[:n]), total, err == io.EOF)
}

// Output:
// ok 2 true
```

Kết quả ok 2 true cho biết có hai byte hợp lệ và đồng thời đã tới cuối nguồn. Với CountingReader, việc cần làm là cộng đúng n vào tổng rồi trả nguyên n và err. Nếu chỉ cộng khi err bằng nil, bộ đếm sẽ thiếu dữ liệu ở những reader trả byte cuối cùng cùng lỗi.

Đoạn bổ sung hỏi riêng n có dương và err có khác nil hay không. Cả hai đều là true, nhắc rằng hai điều này không loại trừ nhau. Bạn dùng lại LastReader và import fmt từ chương trình trên.

```go
r := LastReader{}
n, err := r.Read(make([]byte, 8))
fmt.Println(n > 0, err != nil) // true true
```

## 5. Why & Trade-offs

Lớp bọc nên giữ thành phần bên trong bằng một trường có tên khi muốn tự kiểm soát những phương thức được công bố. Nếu nhúng một kiểu reader cụ thể còn có WriteTo, io.Copy có thể chọn WriteTo thay vì đi qua Read mà bạn dùng để đếm. Nhúng riêng interface io.Reader chỉ đưa ra phương thức Read đã khai báo trong interface ấy.

Bộ đếm trong bài là tổng byte đã đọc từ khi tạo CountingReader, nên gặp EOF không làm tổng trở về 0. Nếu cho nhiều goroutine cùng gọi lớp bọc, bạn còn cần đồng bộ bộ đếm và xem reader bên trong có hỗ trợ cách dùng ấy hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Interface_types](https://go.dev/ref/spec#Interface_types); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewCountingReader và Read để mỗi lần đọc chỉ gọi reader bên trong đúng một lần. Sau lời gọi, lớp bọc cần cộng n vào tổng rồi trả nguyên n và error, kể cả khi vừa có byte đọc được vừa có lỗi. Constructor phải từ chối interface nil vì không có reader để dùng. Bài không yêu cầu hỗ trợ interface khác nil nhưng chứa một con trỏ nil thuộc kiểu reader cụ thể.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu nhúng io.Reader thay vì giữ trong trường có tên, điều gì thay đổi? Nếu nhúng kiểu reader cụ thể có WriteTo, liệu có đường gọi bỏ qua bộ đếm không? Gặp EOF có nên xóa bộ đếm không?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a11 contains an intentionally unfinished student exercise.
package a11

import (
	"io"
)

type CountingReader struct {
	inner io.Reader
	bytes int
}

func (r *CountingReader) Bytes() int { return r.bytes }

func NewCountingReader(inner io.Reader) (*CountingReader, error) {
	panic("exercise not implemented")
}
func (r *CountingReader) Read(p []byte) (int, error) {
	panic("exercise not implemented")
}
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

### Đáp án bài tập 2

Nếu nhúng io.Reader, chỉ các phương thức của interface ấy được đưa ra ngoài; trong trường hợp này đó là Read. Nhưng nếu nhúng kiểu cụ thể có thêm WriteTo, lớp bọc có thể vô tình đáp ứng io.WriterTo và io.Copy sẽ gọi đường đó, bỏ qua Read đếm byte. Trường có tên giúp bạn chủ động viết các lời gọi được phép đi qua lớp bọc.

EOF chỉ cho biết không còn dữ liệu để đọc, không có nghĩa tổng dữ liệu trước đó biến mất. Vì vậy bộ đếm giữ nguyên khi n=0 và vẫn cộng khi n>0 dù có lỗi. Nếu cần reset, nên có thao tác reset với quy tắc riêng, không gắn ngầm vào EOF.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session019

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
