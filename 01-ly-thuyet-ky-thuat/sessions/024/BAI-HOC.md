# Session 024 — Panic, recover và error boundaries

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách bắt panic đúng nơi, trả lỗi rõ ràng và vẫn đóng tài nguyên đúng một lần.

## 2. Fundamental concepts

Error phù hợp với lỗi mà luồng chương trình có thể dự kiến và xử lý, chẳng hạn dữ liệu nhập sai hoặc file không tồn tại. Panic dừng đường chạy bình thường của hàm rồi đi ngược qua các hàm đang gọi để chạy defer. Bạn không nên dùng panic thay mọi error, vì bên gọi sẽ khó biết thao tác nào có thể thất bại theo cách thông thường.

Recover chỉ bắt được panic khi nó được gọi trực tiếp trong hàm defer của cùng goroutine đang panic. Khi bắt được, hàm chứa defer kết thúc; chương trình không quay lại câu lệnh ngay sau panic để làm tiếp. Nếu cần báo kết quả lỗi sau khi bắt, một kết quả trả về có tên giúp defer đặt lỗi mà bên gọi sẽ nhận.

Việc bắt panic không tự sửa dữ liệu đã bị thay đổi một phần trước đó. Một nơi nhận callback chỉ nên cho phép tiếp tục khi biết có thể bỏ kết quả của công việc lỗi và giữ dữ liệu còn đáng tin. Panic từ goroutine mới không nằm trong đường defer của goroutine tạo nó, nên cần cách báo lỗi và dọn tài nguyên riêng nếu muốn quản lý.

Hàm run dưới đây bắt panic đồng bộ và chuyển thành error, để main nhìn thấy trạng thái thất bại. Hàm trace bên cạnh dùng hai defer để bạn theo dõi thứ tự chạy ngược khi return. Cả hai nằm trong một chương trình độc lập và không cần chủ động gây lỗi cho tiến trình khác.

## 3. Mental model

Error là kết quả mà caller được kỳ vọng xử lý; panic làm gián đoạn đường chạy hiện tại. Recover chỉ có tác dụng trong goroutine đang panic và tại vị trí defer phù hợp, nên nó không thay cho error handling thông thường.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func run() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	panic("boom")
}

func main() {
	fmt.Println(run())
	trace := func() (n int) {
		defer func() { n++ }()
		defer func() { n *= 2 }()
		return 3
	}
	fmt.Println(trace())
}

// Output:
// panic: boom
// 7
```

Run trả lỗi có nội dung panic: boom sau khi defer bắt giá trị "boom". Với trace, return gán n=3 trước, sau đó defer đăng ký sau nhân đôi thành 6, rồi defer đăng ký trước cộng một thành 7. Dòng kết quả 7 vì vậy đến từ thứ tự thực thi cụ thể, không phải vì các defer chạy ngay lúc được đăng ký.

Đoạn bổ sung gọi recover khi chưa có quá trình panic đang đi qua một deferred function. Nó trả nil và không đăng ký bất cứ bộ bắt panic nào cho tương lai. Bạn đặt đoạn này trong main để thấy gọi recover trước một đoạn nguy hiểm không có tác dụng như defer.

```go
// Trong hàm thường, trước panic:
p := recover()
fmt.Println(p == nil) // true; không đăng ký bắt panic sau này
```

## 5. Why & Trade-offs

RunOwned nhận trách nhiệm đóng resource, nên phải Close đúng một lần cả khi callback trả lỗi, callback nil hoặc callback panic. Lỗi công việc, lỗi chuyển từ panic và lỗi Close có thể cùng tồn tại; errors.Join giúp giữ những nguyên nhân ấy. Nếu panic chứa error, dùng %w để errors.Is vẫn nhận diện được nguyên nhân gốc.

Bài không bắt panic của Close và không hứa hỗ trợ con trỏ nil bên trong interface. Với Go 1.25 mặc định, panic(nil) được recover dưới dạng lỗi khác nil, nên không được báo nhầm rằng callback thành công. Defer chạy khi return hoặc panic, nhưng không được chạy bởi os.Exit hay khi tiến trình bị kết thúc từ bên ngoài.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Handling_panics](https://go.dev/ref/spec#Handling_panics); [Go official: defer-panic-and-recover](https://go.dev/blog/defer-panic-and-recover); [Go official: errors@go1.25.0#Join](https://pkg.go.dev/errors@go1.25.0#Join).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết RunOwned để nhận trách nhiệm quản lý resource khác nil rồi Close đúng một lần sau operation. Quy tắc đóng ấy vẫn áp dụng nếu callback nil, trả lỗi hoặc panic. Kết quả cần dùng errors.Join để giữ lỗi operation, lỗi được chuyển từ panic và lỗi Close; nếu giá trị panic là error, errors.Is vẫn phải tìm được nguyên nhân gốc.

   Hàm chỉ bắt panic đồng bộ trong goroutine hiện tại và không được nuốt panic do chính Close gây ra. Bài không yêu cầu hỗ trợ interface khác nil nhưng chứa con trỏ nil. Hãy giữ các giới hạn đó rõ ràng thay vì cố bắt mọi tình huống ngoài phạm vi callback.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên recover mọi hàm để dịch vụ luôn tiếp tục chạy không? Nếu callback tạo goroutine mới rồi goroutine đó panic, RunOwned có bắt được không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
trace := func() (n int) {
    defer func(){ n++ }()
    defer func(){ n *= 2 }()
    return 3
}
fmt.Println(trace())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func broken() {
    recover()
    panic("boom")
}
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a25 contains the student exercise.
package a25

import (
	"io"
)

func RunOwned(resource io.Closer, operation func() error) (err error) {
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

RunOwned từ chối resource nil trước vì chưa có tài nguyên hợp lệ để nhận trách nhiệm đóng. Sau đó nó đăng ký defer bao quanh operation: nếu recover thấy panic chứa error, hàm bọc bằng %w; nếu panic là giá trị khác, hàm định dạng nó thành thông tin lỗi. Named result err giúp defer giữ cả kết quả mà operation đã trả trước đó.

Trong chính defer, resource.Close được gọi một lần rồi errors.Join ghép lỗi công việc, lỗi từ panic và lỗi đóng. Operation nil được trả thành lỗi sau khi đã đặt defer, nên resource vẫn được đóng. Panic của Close xảy ra trong bước đóng và không được lời gọi recover trước đó nuốt lại; đây là giới hạn có chủ ý của bài.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func RunOwned(resource io.Closer, operation func() error) (err error) {
	if resource == nil {
		return fmt.Errorf("nil resource")
	}
	defer func() {
		var panicErr error
		if p := recover(); p != nil {
			if cause, ok := p.(error); ok {
				panicErr = fmt.Errorf("operation panic: %w", cause)
			} else {
				panicErr = fmt.Errorf("operation panic: %v", p)
			}
		}
		err = errors.Join(err, panicErr, resource.Close())
	}()
	if operation == nil {
		return fmt.Errorf("nil operation")
	}
	return operation()
}
```

### Đáp án bài tập 2

Recover ở mọi hàm có thể khiến chương trình tiếp tục dùng dữ liệu đã bị sửa dở mà không còn giữ đúng các điều kiện cần thiết. Chỉ nên chuyển panic thành một công việc thất bại tại nơi có thể cô lập và bỏ kết quả lỗi ấy. Với lỗi đầu vào dự kiến, trả error ngay từ đầu thường làm luồng xử lý rõ hơn.

Callback tạo goroutine mới thì panic ở goroutine đó không được defer của RunOwned bắt. Nếu công việc con cần tiếp tục được quản lý, nó phải có cách báo lỗi, dọn tài nguyên và kết thúc riêng. Giữ cả lỗi đóng và lỗi chính giúp bên gọi biết điều gì đã thất bại thay vì chỉ nhìn một thông báo bị ghi đè.


### Đáp án bài tập 3 (đoán kết quả)

Kết quả của trace là `7`. Return 3 trước hết gán 3 vào kết quả có tên n, rồi hàm bắt đầu chạy các defer trước khi trả cho bên gọi. Các defer chạy ngược thứ tự đã đăng ký.

Vì vậy hàm nhân đôi chạy trước và đổi n từ 3 thành 6, rồi hàm cộng một đổi n thành 7. Bên gọi nhận giá trị cuối cùng ấy vì cả hai closure sửa trực tiếp biến kết quả n. Việc đổi một biến cục bộ với kết quả không có tên không tự có cùng ý nghĩa.

### Đáp án bài tập 4 (tìm lỗi)

Recover trong broken được gọi khi chưa có panic đang đi qua defer, nên nó chỉ trả nil. Nó không đăng ký một nơi bắt lỗi cho lệnh panic xảy ra về sau. Để bắt panic, cần gọi recover trực tiếp trong một hàm defer thuộc cùng goroutine.

Nếu muốn sau khi bắt panic bên gọi nhận error, hàm có thể dùng kết quả trả về có tên để defer gán lỗi. Không chuyển recover vào helper được gọi từ defer rồi coi đó là cùng cách hoạt động, vì Go yêu cầu lời gọi trực tiếp trong deferred function. Khi còn cần Close tài nguyên, hãy kết hợp với trách nhiệm đóng như RunOwned.

Một cách sửa cụ thể là:

```go
func fixed() (err error) {
    defer func() {
        if p := recover(); p != nil { err = fmt.Errorf("callback panic: %v", p) }
    }()
    panic("boom")
}
// fixed() returns a non-nil error; use RunOwned when cleanup is required.
```

Bạn có thể chạy các test trong phần tests của [bài học](../024/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session024

go 1.25.0
```

#### `reference.go`

```go
// Package a25 demonstrates Panic, recover, errors và resource boundaries.
package a25

import (
	"errors"
	"fmt"
	"io"
)

func RunOwned(resource io.Closer, operation func() error) (err error) {
	if resource == nil {
		return fmt.Errorf("nil resource")
	}
	defer func() {
		var panicErr error
		if p := recover(); p != nil {
			if cause, ok := p.(error); ok {
				panicErr = fmt.Errorf("operation panic: %w", cause)
			} else {
				panicErr = fmt.Errorf("operation panic: %v", p)
			}
		}
		err = errors.Join(err, panicErr, resource.Close())
	}()
	if operation == nil {
		return fmt.Errorf("nil operation")
	}
	return operation()
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a25

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type closer struct {
	calls int
	err   error
}

func (c *closer) Close() error { c.calls++; return c.err }
func TestOwned(t *testing.T) {
	opErr := errors.New("op")
	closeErr := errors.New("close")
	for _, panics := range []bool{false, true} {
		c := &closer{err: closeErr}
		err := RunOwned(c, func() error {
			if panics {
				panic(opErr)
			}
			return opErr
		})
		if c.calls != 1 || !errors.Is(err, opErr) || !errors.Is(err, closeErr) {
			t.Fatal(panics, c.calls, err)
		}
	}
	c := &closer{}
	if err := RunOwned(c, func() error { return nil }); err != nil || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	c = &closer{}
	if err := RunOwned(c, nil); err == nil || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	c = &closer{}
	if err := RunOwned(c, func() error { panic("boom") }); err == nil || !strings.Contains(err.Error(), "boom") || c.calls != 1 {
		t.Fatal(err, c.calls)
	}
	if err := RunOwned(nil, func() error { return nil }); err == nil {
		t.Fatal("nil accepted")
	}
	c = &closer{}
	if err := RunOwned(c, func() error { panic(nil) }); err == nil || c.calls != 1 {
		t.Fatal("panic nil lost", err, c.calls)
	}
}

func Example() {
	c := &closer{}
	err := RunOwned(c, func() error { panic("bad plugin") })
	fmt.Println(c.calls, err != nil)
	err = RunOwned(&closer{}, func() error { return nil })
	fmt.Println(err)
	// Output:
	// 1 true
	// <nil>
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
