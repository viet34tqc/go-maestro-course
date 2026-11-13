# Session 021 — Deferred cleanup

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách close tài nguyên đúng một lần và giữ cả lỗi xử lý lẫn lỗi đóng.

## 2. Fundamental concepts

defer đăng ký một lời gọi sẽ chạy khi hàm hiện tại kết thúc, kể cả khi hàm trả về sớm. Điều này phù hợp với việc đóng tài nguyên: sau khi nhận trách nhiệm quản lý reader, bạn đăng ký Close trước khi đi vào các nhánh đọc và xử lý. Nhờ vậy mỗi nhánh không phải tự nhớ đóng một lần riêng.

Công việc chính và thao tác Close đều có thể thất bại. Nếu chỉ gán lỗi Close vào err, bạn có thể làm mất lỗi đọc hoặc lỗi xử lý trước đó. errors.Join giữ nhiều nguyên nhân trong cùng kết quả, còn kết quả trả về có tên cho phép defer bổ sung lỗi Close ngay trước khi hàm thực sự trả cho bên gọi.

Ví dụ dưới không mở tài nguyên thật mà tạo hai lỗi để bạn theo dõi thứ tự ghép kết quả. Hàm work đặt lỗi công việc trước, rồi defer bổ sung lỗi đóng khi hàm kết thúc. Bạn có thể chạy chương trình độc lập để xem cả hai thông báo còn được giữ.

## 3. Mental model

Ai mở hoặc nhận ownership của resource thì phải biết ai đóng nó. Defer gắn việc đóng với lúc function kết thúc, nên defer trong vòng lặp dài có thể giữ nhiều resources lâu hơn bạn tưởng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func work() (err error) {
	defer func() { err = errors.Join(err, errors.New("close failed")) }()
	return errors.New("read failed")
}

func main() {
	err := work()
	fmt.Println(err)
}

// Output:
// read failed
// close failed
```

Dòng read failed xuất phát từ kết quả của work trước khi defer chạy. Dòng close failed được thêm trong defer bằng errors.Join, nên lỗi đóng không ghi đè nguyên nhân ban đầu. Trong lab, bên gọi có thể dùng errors.Is để kiểm tra từng lỗi thay vì phải tách hai dòng thông báo.

Đối số của một lời gọi defer được tính ngay khi đăng ký lời gọi ấy. Trong đoạn bổ sung, số 1 đã được lưu cho Println trước khi n đổi thành 2, nên lúc hàm kết thúc nó vẫn in 1. Bạn đặt đoạn này trong main để nhìn rõ thời điểm defer chạy.

```go
n := 1
defer fmt.Println(n) // in 1 khi hàm kết thúc
n = 2
```

## 5. Why & Trade-offs

Nếu đặt defer trong vòng lặp mở nhiều file, các file chỉ được đóng khi hàm chứa vòng lặp kết thúc, không phải khi từng lượt xong. Bạn có thể tách công việc mỗi lượt thành hàm nhỏ để tài nguyên của lượt đó được đóng sớm. Khi cố ý dùng closure trong defer, hãy nhớ closure có thể đọc biến tại lúc chạy thay vì lưu sẵn đối số.

Defer chạy trên đường return và khi panic đang đi ngược qua các hàm, nhưng nó không tự bắt panic. os.Exit cũng không thực hiện các defer đang chờ, nên cần đặt quyết định kết thúc tiến trình ngoài các hàm đang chịu trách nhiệm dọn tài nguyên.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Defer_statements](https://go.dev/ref/spec#Defer_statements); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Process để sau khi nhận reader hợp lệ, hàm luôn Close đúng một lần trên mọi đường trả về. Hàm cần đọc toàn bộ dữ liệu trước khi gọi use; nếu đọc lỗi, nó không được gọi use với dữ liệu chưa hoàn chỉnh. Nếu use nil, hàm vẫn phải đóng reader trước khi trả lỗi. Hãy dùng errors.Join để giữ cả lỗi đọc/use và lỗi Close, thay vì để lỗi sau ghi đè lỗi trước.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao defer trong vòng lặp giữ tài nguyên đến cuối hàm? Đối số của defer được tính lúc nào? Có nên để lỗi Close ghi đè lỗi xử lý chính?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a14 contains an intentionally unfinished student exercise.
package a14

import (
	"io"
)

func Process(r io.ReadCloser, use func([]byte) error) (err error) {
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

### Đáp án bài tập 2

Defer gắn với lần gọi hàm đang chứa nó, không gắn với khối vòng lặp. Vì vậy một vòng lặp có thể giữ nhiều tài nguyên đến cuối hàm nếu mỗi lượt chỉ đăng ký Close. Tách thành hàm phụ hoặc đóng rõ ở từng lượt giúp giới hạn số tài nguyên còn mở.

Đối số của deferred call được tính lúc đăng ký; closure lại có thể đọc biến khi nó thực sự chạy. Process dùng đặc điểm thứ hai để thêm lỗi Close vào err cuối cùng. Không nên để lỗi Close luôn ghi đè lỗi chính, vì errors.Join giữ được cả hai nguyên nhân cho bên gọi.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session021

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
