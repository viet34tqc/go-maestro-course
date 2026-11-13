# Session 038 — Deterministic testing

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 034](../034/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Retry` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Retry là thử lại một thao tác sau khi nó thất bại. Để kiểm tra logic retry, test không cần chờ mạng thực sự lỗi: một hàm giả có thể chủ động trả lỗi ở lần đầu rồi thành công ở lần sau. Nhờ vậy số lần gọi và kết quả đều có thể dự đoán được.

Ví dụ đầu dùng biến calls để ghi lại lịch sử gọi. Nó giúp phân biệt “cuối cùng thành công” với “đã thử đúng số lần cần thiết”.

## 3. Mental model

Test tốt điều khiển nguyên nhân rồi quan sát kết quả. Dùng clock hoặc signal do test kiểm soát để biết công việc đã tới bước nào, thay vì chờ một khoảng thời gian rồi hy vọng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	temporary := errors.New("temporary")
	calls := 0
	fake := func() error {
		calls++
		if calls == 1 {
			return temporary
		}
		return nil
	}
	fmt.Println(errors.Is(fake(), temporary))
	fmt.Println(fake(), calls)
}

// Output:
// true
// <nil> 2
```

Hàm fake tăng calls mỗi khi được gọi. Ở lần đầu, nó trả đúng giá trị temporary nên errors.Is in true; ở lần thứ hai, nó trả nil và calls đã bằng 2. Hai dòng kết quả cho thấy ta điều khiển được cả nguyên nhân lỗi lẫn thời điểm thành công mà không dùng sleep.

Trong test của Retry, bạn có thể dùng cùng cách này để tạo lỗi vĩnh viễn, lỗi tạm thời kéo dài hoặc thành công ngay. Mỗi tình huống nên kiểm tra số lần gọi, không chỉ kiểm tra giá trị lỗi cuối.

Ví dụ thứ hai: Khi attempts bằng 3 và callback luôn trả ErrTemporary, test phải thấy đúng ba lần gọi. Nếu callback trả lỗi cố định không thuộc loại này, số lần gọi chỉ là một. Khi context đã hủy từ trước, callback không được chạy lần nào.

## 5. Why & Trade-offs

Hàm giả giúp kiểm tra retry mà không phụ thuộc tốc độ mạng hoặc lịch chạy của máy. Khi triển khai thực tế, backoff và giới hạn tổng thời gian còn cần được thiết kế riêng. Với thao tác ghi, phải biết lần thử lại có an toàn hay không; lỗi tạm thời hoặc timeout không chứng minh lần trước chưa ghi thành công.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/tutorial/add-a-test)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Retry(ctx context.Context, attempts int, fn func() error) error
```

Hãy giữ các hành vi sau khi triển khai:

- Attempts phải lớn hơn 0 và fn không được nil. Nếu context đã hủy, Retry phải trả lỗi context mà không gọi thêm fn.
- Chỉ thử lại khi errors.Is nhận ra ErrTemporary. Nếu fn thành công hoặc trả lỗi khác, dừng ngay ở lần đó.
- Nếu đã dùng hết attempts, trả lỗi tạm thời cuối cùng. Không thêm sleep vào bài này vì chưa mô phỏng khoảng chờ giữa các lượt.


#### Bài tập 2 — Giải thích

Vì sao không chỉ kiểm tra helper nội bộ được gọi? Thử lại create-payment cần điều kiện gì ngoài ErrTemporary?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../038/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for i := 0; i < attempts; i++ {
	if fn() == nil {
		return nil
	}
}
return ErrTemporary
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary")

func Retry(ctx context.Context, attempts int, fn func() error) error {
	panic("exercise not implemented")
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
func Retry(ctx context.Context,attempts int,fn func()error)error
```

Kiểm tra attempts lớn hơn 0 và fn khác nil trước khi vào vòng lặp. Ở đầu mỗi lượt, đọc ctx.Err; nếu context đã hủy thì trả ngay, không gọi fn. Sau đó gọi fn và xét errors.Is với ErrTemporary.

Nếu fn trả nil hoặc một lỗi không thuộc ErrTemporary, trả kết quả đó ngay. Chỉ lỗi tạm thời mới cho phép bước sang lượt tiếp theo. Khi hết attempts, trả chính lỗi tạm thời cuối cùng để bên gọi còn nhận ra nguyên nhân. Bài này không mô phỏng backoff, tức khoảng chờ giữa các lượt, nên không tự thêm sleep.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b07
```

### Đáp án bài tập 2

Kiểm tra một helper nội bộ được gọi sẽ làm test phụ thuộc cách tổ chức mã. Khi refactor, helper có thể biến mất dù hành vi người dùng nhìn thấy vẫn đúng. Hãy kiểm tra kết quả và số lần gọi dependency giả để giữ test gắn với yêu cầu thực sự.

Với create-payment, ErrTemporary chưa đủ để thử lại an toàn. Server có thể đã thu tiền rồi mới làm client bị timeout. Cần idempotency key hoặc cơ chế tương đương để cùng yêu cầu không thu tiền hai lần.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
<nil> 2
```

Lần gọi đầu trả temporary và làm calls thành 1. Lần tiếp theo trả nil và tăng calls thành 2, đúng lịch mà fake được viết để mô phỏng.

### Đáp án tìm và sửa lỗi

Vòng lặp đang thử lại mọi lỗi rồi thay nguyên nhân cuối bằng ErrTemporary. Hãy chỉ tiếp tục khi errors.Is nhận ra lỗi tạm thời; các lỗi khác phải trả ngay. Test callback trả lỗi cố định cần thấy một lần gọi và vẫn nhận ra đúng lỗi gốc.

Bạn có thể đối chiếu [bài học](../038/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session038

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
