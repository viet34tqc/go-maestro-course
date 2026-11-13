# Session 022 — io.Reader, io.Writer và streaming

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách copy dữ liệu có giới hạn, giữ dữ liệu đã đọc khi có lỗi và phát hiện quá cỡ.

## 2. Fundamental concepts

io.Reader là thành phần đọc dữ liệu vào một buffer, tức vùng nhớ tạm do bên gọi đưa vào. Read trả n cho biết số byte vừa được điền và err cho biết tình trạng đọc. Hai kết quả phải được xét cùng nhau: một lần đọc hợp lệ có thể trả n>0 cùng io.EOF hoặc một lỗi khác, nên cần xử lý phần buf[:n] trước khi quyết định dừng vì lỗi.

io.Writer là nơi nhận dữ liệu được ghi ra, chẳng hạn file, socket hoặc bytes.Buffer. Ghi từng phần thay vì giữ toàn bộ đầu vào trong bộ nhớ gọi là streaming. Nếu Writer ghi ít hơn số byte cần ghi, kết quả ấy cũng phải được xử lý như ghi thiếu chứ không thể mặc định cả phần dữ liệu đã được gửi thành công.

io.LimitReader giúp chặn lượng dữ liệu được đọc nhưng chỉ đọc tối đa max byte chưa chứng minh nguồn hết dữ liệu. Để phân biệt một nguồn có đúng max byte với nguồn còn thêm dữ liệu, CopyBounded đọc thử một byte sau phần đã copy. Byte đọc thêm dùng để kiểm tra kích thước, không được ghi vào đầu ra.

Chương trình dưới giới hạn phần được ghi ở ba byte trong khi nguồn có bốn byte. Sau khi copy abc, nó thử đọc thêm đúng một byte và bỏ byte kiểm tra ấy. Bạn chạy chương trình để theo dõi riêng dữ liệu đầu ra và số byte nguồn còn lại.

## 3. Mental model

Reader và Writer mô tả luồng bytes theo từng đợt. Một lần Read không hứa trả toàn bộ dữ liệu; hãy theo dõi cả số bytes đã đọc lẫn error, đặc biệt khi dữ liệu và io.EOF cùng được trả về.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func main() {
	src := strings.NewReader("abcd")
	var dst bytes.Buffer
	n, err := io.Copy(&dst, io.LimitReader(src, 3))
	extra, probeErr := io.CopyN(io.Discard, src, 1)
	fmt.Println(n, dst.String(), err)
	fmt.Println(extra, probeErr, src.Len())
}

// Output:
// 3 abc <nil>
// 1 <nil> 0
```

Dòng đầu cho biết đã ghi ba byte abc và không gặp lỗi trong bước copy. Dòng sau cho biết lần đọc thử lấy được một byte, nên nguồn thực sự vượt giới hạn và không còn byte nào sau probe. CopyBounded dùng kết quả đó để trả ErrTooLarge, đồng thời giữ nguyên ba byte đã ghi.

Đoạn bổ sung đọc abc bằng buffer chỉ chứa được hai byte. Lần đọc đầu lấy ab, lần tiếp lấy c; cả hai đều là dữ liệu cần xử lý dù lần sau ít hơn kích thước buffer. Bạn dùng import strings và fmt, đặt đoạn trong main; reader khác còn có thể trả phần cuối cùng cùng lỗi.

```go
r := strings.NewReader("abc")
buf := make([]byte, 2)
n, err := r.Read(buf)
fmt.Println(n, string(buf[:n]), err) // 2 ab <nil>
n, err = r.Read(buf)
fmt.Println(n, string(buf[:n]), err) // 1 c <nil>
```

## 5. Why & Trade-offs

Khi đang ghi trực tiếp vào Writer bất kỳ, không có cách hoàn tác chung để xóa phần đã ghi nếu sau đó phát hiện đầu vào quá lớn. Muốn chỉ công bố đầu ra sau khi hợp lệ, bạn cần bộ nhớ có giới hạn, file tạm hoặc nơi ghi có giao dịch. Việc đọc thử còn lấy thêm một byte khỏi nguồn, nên bên gọi không được giả định byte ấy vẫn chờ cho lần đọc sau.

Lời giải dùng LimitReader rồi CopyN một byte để tránh phép cộng max+1 có thể tràn int64. Nếu ghi lỗi thì hàm dừng ngay; nếu đọc thử không lấy được byte nào nhưng gặp lỗi riêng, lỗi ấy phải được trả lại. Hàm không Close src/dst vì trách nhiệm đó vẫn thuộc bên gọi; reader không tiến triển đúng quy tắc io và con trỏ nil bên trong interface nằm ngoài yêu cầu hỗ trợ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: io@go1.25.0#Reader](https://pkg.go.dev/io@go1.25.0#Reader); [Go official: io@go1.25.0#Copy](https://pkg.go.dev/io@go1.25.0#Copy); [Go official: io@go1.25.0#LimitReader](https://pkg.go.dev/io@go1.25.0#LimitReader).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết CopyBounded để copy từng phần mà không giữ toàn bộ input trong bộ nhớ. Hàm chỉ được ghi tối đa max byte; nếu nguồn còn ít nhất một byte nữa, nó trả ErrTooLarge và chỉ lấy khỏi nguồn tối đa max+1 byte. Phần đầu ra đã ghi vẫn được giữ khi có lỗi, để bên gọi biết công việc đã tiến đến đâu.

   Hàm phải trả lại lỗi đọc hoặc ghi, đồng thời từ chối max âm và src/dst là interface nil. Nó không được tự Close src hoặc dst vì bên gọi vẫn giữ trách nhiệm quản lý hai tài nguyên ấy. Reader phải tuân thủ quy tắc io và có tiến triển phù hợp; interface chứa con trỏ nil thuộc kiểu cụ thể nằm ngoài phạm vi phải hỗ trợ.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có thể ghi từng phần thẳng vào Writer bất kỳ mà bảo đảm không đổi đầu ra nếu input quá lớn không? Đọc thử thêm một byte làm thay đổi vị trí đọc thế nào?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
r := strings.NewReader("abc")
buf := make([]byte,2)
n1,e1 := r.Read(buf)
fmt.Println(n1,string(buf[:n1]),e1)
n2,e2 := r.Read(buf)
fmt.Println(n2,string(buf[:n2]),e2)
n3,e3 := r.Read(buf)
fmt.Println(n3,e3 == io.EOF)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
buf := make([]byte,8)
n, err := r.Read(buf)
if err != nil { return err }
_, err = dst.Write(buf[:n])
return err
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a24 contains the student exercise.
package a24

import (
	"errors"
	"io"
)

var ErrTooLarge = errors.New("input exceeds limit")

func CopyBounded(dst io.Writer, src io.Reader, max int64) (int64, error) {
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

### Đáp án bài tập 2

Writer như socket không có thao tác chung để thu lại các byte đã gửi. Vì vậy vừa ghi trực tiếp từng phần vừa hứa không thay đổi đầu ra khi input quá lớn là hai yêu cầu không thể bảo đảm với mọi Writer. Bạn cần một nơi giữ tạm hoặc nơi có khả năng giao dịch nếu muốn chỉ xuất khi toàn bộ dữ liệu đã được chấp nhận.

Đọc thêm một byte giúp phân biệt đúng giới hạn với vượt giới hạn, nhưng làm vị trí nguồn tiến thêm. Nó không giải quyết việc nguồn đọc chậm hoặc không phản hồi: io.Reader không có context trong chữ ký. Cơ chế hủy hoặc deadline phải do tài nguyên bên dưới và bên quản lý nó hỗ trợ.


### Đáp án bài tập 3 (đoán kết quả)

Ba dòng được in là `2 ab <nil>`, `1 c <nil>` và `0 true`. Lần Read đầu điền đầy buffer hai byte bằng ab. Lần tiếp chỉ còn c nên trả n=1; chương trình phải đọc buf[:n] để không in phần byte cũ còn trong buffer.

Đây là cách strings.Reader báo hết dữ liệu: sau khi trả c với nil error, lần gọi kế tiếp mới trả 0,io.EOF. Một io.Reader khác được phép trả byte cuối cùng cùng io.EOF, nên không lấy riêng trình tự của ví dụ này làm quy tắc bắt buộc cho mọi reader.

### Đáp án bài tập 4 (tìm lỗi)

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


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session022

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
