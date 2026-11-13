# Session 038 — Lời giải: Deterministic testing

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Retry(ctx context.Context,attempts int,fn func()error)error
```

Kiểm tra attempts lớn hơn 0 và fn khác nil trước khi vào vòng lặp. Ở đầu mỗi lượt, đọc ctx.Err; nếu context đã hủy thì trả ngay, không gọi fn. Sau đó gọi fn và xét errors.Is với ErrTemporary.

Nếu fn trả nil hoặc một lỗi không thuộc ErrTemporary, trả kết quả đó ngay. Chỉ lỗi tạm thời mới cho phép bước sang lượt tiếp theo. Khi hết attempts, trả chính lỗi tạm thời cuối cùng để bên gọi còn nhận ra nguyên nhân. Bài này không mô phỏng backoff, tức khoảng chờ giữa các lượt, nên không tự thêm sleep.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b07
```

## Đáp án bài tập 2

Kiểm tra một helper nội bộ được gọi sẽ làm test phụ thuộc cách tổ chức mã. Khi refactor, helper có thể biến mất dù hành vi người dùng nhìn thấy vẫn đúng. Hãy kiểm tra kết quả và số lần gọi dependency giả để giữ test gắn với yêu cầu thực sự.

Với create-payment, ErrTemporary chưa đủ để thử lại an toàn. Server có thể đã thu tiền rồi mới làm client bị timeout. Cần idempotency key hoặc cơ chế tương đương để cùng yêu cầu không thu tiền hai lần.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
<nil> 2
```

Lần gọi đầu trả temporary và làm calls thành 1. Lần tiếp theo trả nil và tăng calls thành 2, đúng lịch mà fake được viết để mô phỏng.

## Đáp án tìm và sửa lỗi

Vòng lặp đang thử lại mọi lỗi rồi thay nguyên nhân cuối bằng ErrTemporary. Hãy chỉ tiếp tục khi errors.Is nhận ra lỗi tạm thời; các lỗi khác phải trả ngay. Test callback trả lỗi cố định cần thấy một lần gọi và vẫn nhận ra đúng lỗi gốc.

Bạn có thể đối chiếu [bài học](../038/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session038

go 1.25.0
```

### `main.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary")

func Retry(ctx context.Context, attempts int, fn func() error) error {
	if attempts < 1 || fn == nil {
		return errors.New("invalid retry policy")
	}
	var err error
	for i := 0; i < attempts; i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		err = fn()
		if !errors.Is(err, ErrTemporary) {
			return err
		}
	}
	return err
}
func main() {
	calls := 0
	err := Retry(context.Background(), 3, func() error {
		calls++
		if calls < 2 {
			return ErrTemporary
		}
		return nil
	})
	fmt.Println(calls, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestRetry(t *testing.T) {
	permanent := errors.New("permission denied")
	for _, tc := range []struct {
		name                string
		sequence            []error
		attempts, wantCalls int
		want                error
	}{{"success", []error{nil}, 3, 1, nil}, {"recovered", []error{fmt.Errorf("upstream: %w", ErrTemporary), nil}, 3, 2, nil}, {"bounded", []error{ErrTemporary, ErrTemporary}, 2, 2, ErrTemporary}, {"permanent", []error{permanent}, 3, 1, permanent}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := Retry(context.Background(), tc.attempts, func() error {
				if calls >= len(tc.sequence) {
					t.Fatal("extra call")
				}
				e := tc.sequence[calls]
				calls++
				return e
			})
			if calls != tc.wantCalls || !errors.Is(err, tc.want) {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Retry(ctx, 3, func() error { t.Fatal("called after cancel"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Retry(context.Background(), 0, func() error { return nil }); err == nil {
		t.Fatal("zero attempts accepted")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
