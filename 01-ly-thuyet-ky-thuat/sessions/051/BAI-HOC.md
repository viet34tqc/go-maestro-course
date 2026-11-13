# Session 051 — Developer experience và documentation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 050](../050/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Run` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một lệnh dễ dùng cần báo rõ cú pháp hợp lệ và trả lỗi mà nơi gọi có thể xử lý. Nếu hàm xử lý lệnh tự gọi os.Exit, test hoặc chương trình đang dùng nó sẽ bị dừng theo. Tách phần xử lý khỏi main giúp kiểm tra và tái sử dụng dễ hơn.

io.Writer là interface cho những nơi nhận dữ liệu ghi, như màn hình, tệp hoặc bytes.Buffer. Ví dụ đầu truyền một buffer vào run để xem chính xác dòng chữ mà lệnh tạo ra.

## 3. Mental model

Developer experience là quãng đường từ checkout tới hiểu và chạy được project. Một hướng dẫn tốt ghi rõ đầu vào, lệnh thực hiện và kết quả mong đợi, để người sau không phải đoán từ máy tác giả.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"fmt"
	"io"
)

func run(name string, out io.Writer) error {
	_, err := fmt.Fprintf(out, "checked %s\n", name)
	return err
}
func main() {
	var out bytes.Buffer
	err := run("edge-1", &out)
	fmt.Print(out.String())
	fmt.Println(err)
}

// Output:
// checked edge-1
// <nil>
```

Hàm run gọi fmt.Fprintf để ghi checked, tên thiết bị và ký tự xuống dòng vào out. Nó trả lại lỗi ghi, vì một writer có thể thất bại dù tên đầu vào đúng. Trong main, bytes.Buffer nhận dữ liệu trong bộ nhớ; Print đưa nội dung ấy ra màn hình rồi Println in lỗi nil.

Điểm quan trọng là run không cần biết out có phải màn hình hay không. Test có thể dùng buffer để so sánh nội dung hoặc writer giả luôn trả lỗi để kiểm tra việc truyền lỗi. Bài Run còn yêu cầu kiểm tra tham số trước khi ghi.

Ví dụ thứ hai: Khi nhận check cùng NAME chỉ có khoảng trắng, Run cần trả lỗi trước khi ghi bất cứ gì. Test dùng bytes.Buffer để kiểm tra buffer vẫn rỗng. Với writer giả trả lỗi, test còn kiểm tra lỗi ấy được chuyển nguyên lên bên gọi.

## 5. Why & Trade-offs

Tách Run khỏi main phù hợp khi lệnh cần test bằng dữ liệu giả hoặc được dùng lại từ nơi khác. Run chỉ trả lỗi, còn main quyết định hiển thị và mã thoát. Bài chỉ yêu cầu chặn writer interface nil; một writer có kiểu riêng nhưng chứa con trỏ nil vẫn cần caller sử dụng đúng theo kiểu đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/testing)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Run(args []string, out io.Writer) error
```

Hãy giữ các hành vi sau khi triển khai:

- Run chỉ nhận đúng hai argument theo dạng check NAME. Sau khi trim NAME, nếu tên rỗng hoặc cấu trúc argument sai thì trả lỗi và không ghi output.
- Với đầu vào hợp lệ, ghi đúng checked NAME kèm xuống dòng. Nếu writer nil thì trả lỗi; nếu writer báo lỗi khi ghi thì giữ lỗi gốc để errors.Is nhận ra.
- Không gọi os.Exit bên trong Run. Việc quyết định dừng tiến trình thuộc nơi gọi hàm.


#### Bài tập 2 — Giải thích

Vì sao không dùng os.Exit trong Run? README ghi go test ./... nhưng người học đang đứng ở repo root thì có vấn đề gì? Hướng dẫn cần ghi thư mục chạy và cách chạy test thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../051/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
fmt.Fprintln(out, "checked", name)
return nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"io"
	"os"
)

func Run(args []string, out io.Writer) error { panic("exercise not implemented") }
func main() {
	if err := Run([]string{"check", "reporting"}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Run(args []string,out io.Writer)error
```

Run trước hết kiểm tra out khác nil và args có đúng hai phần, trong đó phần đầu là check. Bỏ khoảng trắng ngoài NAME rồi từ chối nếu tên còn rỗng. Đặt tất cả các kiểm tra này trước Fprintf để tham số sai không tạo ra dòng output dở dang.

Khi hợp lệ, ghi đúng một dòng checked NAME rồi trả lỗi do Fprintf nhận được. Đừng thay lỗi đó bằng nil hoặc một lỗi mới làm mất nguyên nhân; test cần errors.Is vẫn nhận ra lỗi writer. Main mới là nơi có thể quyết định mã thoát cho chương trình.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b13
```

### Đáp án bài tập 2

Run nên trả error khi argument sai, để bên gọi quyết định hiển thị lỗi hay dừng chương trình. os.Exit bỏ qua defer và dừng toàn tiến trình, nên đặt nó trong Run có thể làm cả phiên test kết thúc.

Lệnh go test ./... lấy phạm vi từ module và thư mục đang đứng, nên chạy ở repo root có thể kiểm tra nhầm nơi hoặc không tìm thấy module của bài. Hướng dẫn cần chỉ rõ thư mục chứa go.mod của session và lệnh kiểm tra bài làm trong thư mục ấy. Nhờ vậy người học biết mình đang kiểm tra đúng implementation, thay vì chạy tests của một project khác.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
checked edge-1
<nil>
```

run ghi một dòng checked edge-1 vào buffer và không gặp lỗi. Main in nội dung buffer trước rồi mới in giá trị lỗi nil.

### Đáp án tìm và sửa lỗi

Fprintln có thể trả lỗi nhưng đoạn sai bỏ qua kết quả đó và luôn báo thành công. Giữ lỗi do thao tác ghi trả về rồi chuyển lên bên gọi. Test dùng writer giả trả một lỗi riêng và kiểm tra errors.Is vẫn nhận ra lỗi ấy.

Bạn có thể đối chiếu [bài học](../051/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session051

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
