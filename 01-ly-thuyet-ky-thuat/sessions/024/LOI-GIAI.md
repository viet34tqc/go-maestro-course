# Session 024 — Lời giải: Panic, recover và error boundaries

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Recover ở mọi hàm có thể khiến chương trình tiếp tục dùng dữ liệu đã bị sửa dở mà không còn giữ đúng các điều kiện cần thiết. Chỉ nên chuyển panic thành một công việc thất bại tại nơi có thể cô lập và bỏ kết quả lỗi ấy. Với lỗi đầu vào dự kiến, trả error ngay từ đầu thường làm luồng xử lý rõ hơn.

Callback tạo goroutine mới thì panic ở goroutine đó không được defer của RunOwned bắt. Nếu công việc con cần tiếp tục được quản lý, nó phải có cách báo lỗi, dọn tài nguyên và kết thúc riêng. Giữ cả lỗi đóng và lỗi chính giúp bên gọi biết điều gì đã thất bại thay vì chỉ nhìn một thông báo bị ghi đè.


## Đáp án bài tập 3 (đoán kết quả)

Kết quả của trace là `7`. Return 3 trước hết gán 3 vào kết quả có tên n, rồi hàm bắt đầu chạy các defer trước khi trả cho bên gọi. Các defer chạy ngược thứ tự đã đăng ký.

Vì vậy hàm nhân đôi chạy trước và đổi n từ 3 thành 6, rồi hàm cộng một đổi n thành 7. Bên gọi nhận giá trị cuối cùng ấy vì cả hai closure sửa trực tiếp biến kết quả n. Việc đổi một biến cục bộ với kết quả không có tên không tự có cùng ý nghĩa.

## Đáp án bài tập 4 (tìm lỗi)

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


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session024

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
