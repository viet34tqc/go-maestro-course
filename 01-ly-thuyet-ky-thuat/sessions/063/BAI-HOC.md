# Session 063 — Caller và shared-work contexts

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Hiểu caller context và shared-work context. Tự viết `SharedFetch`, giải thích một trường hợp thành công và một trường hợp bị từ chối.

## 2. Fundamental concepts

Giả sử A là request đầu tiên cần một snapshot và B cũng muốn đợi cùng dữ liệu đó. A đóng browser trước khi fetch xong, nhưng B vẫn còn chờ. Context của A diễn tả việc A không còn quan tâm; nếu dùng thẳng nó cho công việc chung thì dữ liệu B cần cũng bị hủy theo. Vì vậy cần tách thời gian một caller được chờ khỏi thời gian fetch dùng tài nguyên.

Lab tạo work context bằng WithoutCancel rồi đặt WithTimeout riêng để giữ những giá trị context cần thiết mà không thừa kế việc caller hủy. Caller có thể trả về sớm, còn fetch vẫn có budget, tức khoảng thời gian tối đa được phép chạy, để hoàn tất. Channel kết quả có buffer giúp goroutine không kẹt lúc gửi nếu caller đã đi mất. Hàm này minh họa một read với hai vòng đời, chưa tự gom nhiều request thành một flight; muốn coalescing phải ghép thêm cơ chế như [C15](../062/BAI-HOC.md).

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Caller đang chờ và công việc dùng chung có thể có hai vòng đời khác nhau. Một caller rời đi không nhất thiết hủy việc mà caller khác còn cần; shared work vẫn phải có deadline và đường dừng riêng.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	caller, cancelCaller := context.WithCancel(context.Background())
	work, cancelWork := context.WithTimeout(context.WithoutCancel(caller), time.Minute)
	defer cancelWork()
	cancelCaller()
	_, hasDeadline := work.Deadline()
	fmt.Println(caller.Err() != nil, work.Err() == nil, hasDeadline)
}

// Output:
// true true true
```

Output cho biết caller đã bị hủy nhưng work chưa bị hủy và vẫn có deadline riêng. Không được hiểu kết quả này thành việc goroutine có thể chạy vô hạn: fetch phải truyền context tới thư viện I/O biết kiểm tra hủy và nên dừng theo shutdown của service. Cách tách này cũng không tự áp dụng cho write như đổi mật khẩu, vì thao tác có thể đã ghi dù caller không còn đợi. Write cần quy tắc hoàn tất và xác định kết quả riêng, không chỉ thay context.

## 5. Why & Trade-offs

Tách context phù hợp với một read dùng chung mà việc một người rời đi không nên làm hỏng kết quả người khác đang chờ. Vì fetch có thể tiếp tục sau caller, service phải đặt timeout riêng và có cách dừng nó khi service tắt, thay vì chỉ dùng Background rồi để tự chạy. Đối với write, nhóm phát triển cần quy định kết quả đã ghi và trách nhiệm hoàn tất trước khi quyết định công việc có được tiếp tục sau khi caller hủy hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/context#WithoutCancel).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Nếu caller hủy trong lúc chờ, SharedFetch phải trả về sớm mà không hủy read đang dùng work context riêng. Read đó vẫn phải có deadline hữu hạn; budget bằng 0 cần báo lỗi và caller đã hủy trước lúc gọi không được bắt đầu fetch.
2. **Giải thích:** Leader disconnect trong khi hai followers còn đợi snapshot. Nên hủy fetch ngay không? Có được dùng cùng cách cho thao tác đổi mật khẩu? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

type Fetch func(context.Context) (string, error)
type fetchResult struct {
	v   string
	err error
}

func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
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

Hàm cần viết: `func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	if err := caller.Err(); err != nil {
		return "", err
	}
	if budget <= 0 {
		return "", errors.New("positive shared budget required")
	}
	// Reads only: detach cancellation and bound the independent shared work.
	work, cancel := context.WithTimeout(context.WithoutCancel(caller), budget)
	result := make(chan fetchResult, 1)
	go func() { defer cancel(); v, err := fetch(work); result <- fetchResult{v, err} }()
	select {
	case <-caller.Done():
		return "", caller.Err()
	case r := <-result:
		return r.v, r.err
	case <-work.Done():
		// Completion also cancels work for cleanup. Prefer its buffered result
		// when completion and cancellation become ready together.
		select {
		case r := <-result:
			return r.v, r.err
		default:
			return "", work.Err()
		}
	}
}
```

SharedFetch kiểm tra caller trước khi khởi chạy, nên một request đã bị hủy không tạo thêm read không cần thiết; budget không dương cũng bị từ chối vì chưa có giới hạn thời gian hợp lệ.

Khi bắt đầu read, hàm tạo work context có deadline riêng thay vì thừa kế tín hiệu hủy của caller. Caller chờ bằng select nên có thể rời đi sớm, còn goroutine gửi kết quả vào channel có buffer mà không kẹt vì mất người nhận.

Nếu work context kết thúc cùng lúc goroutine gửi kết quả, nhánh work.Done thử đọc kết quả đã nằm trong buffer trước để không bỏ một kết quả vừa hoàn tất. Fetch vẫn phải hợp tác với deadline của work context, và service thật còn cần nối công việc này với quá trình tắt service.


### Đáp án bài tập 2

**Tình huống:** Leader disconnect trong khi hai followers còn đợi snapshot. Nên hủy fetch ngay không? Có được dùng cùng cách cho thao tác đổi mật khẩu?

Không nên hủy fetch chỉ vì leader disconnect nếu follower vẫn còn cần snapshot. Mỗi caller có thể dừng chờ theo context riêng, trong khi read dùng deadline riêng để hoàn tất cho những người còn đợi. Nếu thiết kế theo dõi được số waiter, hệ thống có thể chọn hủy khi không còn ai cần; đó là quy tắc bổ sung chứ không tự có từ WithoutCancel.

Đổi mật khẩu là write và không nên tự áp dụng cách tách context của read. Khi caller hủy, thao tác có thể đã ghi hoặc sắp ghi, nên cần biết ai chịu trách nhiệm hoàn tất và cách xác định kết quả sau đó. Lab chỉ minh họa vòng đời của một read, chưa phải coalescer nhiều người đợi và chưa cung cấp quy tắc cho write nhạy cảm.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session063

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

type Fetch func(context.Context) (string, error)
type fetchResult struct {
	v   string
	err error
}

func SharedFetch(caller context.Context, budget time.Duration, fetch Fetch) (string, error) {
	if err := caller.Err(); err != nil {
		return "", err
	}
	if budget <= 0 {
		return "", errors.New("positive shared budget required")
	}
	// Reads only: detach cancellation and bound the independent shared work.
	work, cancel := context.WithTimeout(context.WithoutCancel(caller), budget)
	result := make(chan fetchResult, 1)
	go func() { defer cancel(); v, err := fetch(work); result <- fetchResult{v, err} }()
	select {
	case <-caller.Done():
		return "", caller.Err()
	case r := <-result:
		return r.v, r.err
	case <-work.Done():
		// Completion also cancels work for cleanup. Prefer its buffered result
		// when completion and cancellation become ready together.
		select {
		case r := <-result:
			return r.v, r.err
		default:
			return "", work.Err()
		}
	}
}

func main() {
	v, err := SharedFetch(context.Background(), time.Second, func(ctx context.Context) (string, error) { return "read", ctx.Err() })
	fmt.Println(v, err)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import "testing"
import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = time.Second
)

func TestContracts(t *testing.T) {
	initial, initialErr := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ready", nil })
	if initial != "ready" || initialErr != nil {
		t.Fatal(initial, initialErr)
	}

	caller, cancel := context.WithCancel(context.Background())
	entered := make(chan context.Context, 1)
	release := make(chan struct{})
	finished := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := SharedFetch(caller, time.Minute, func(work context.Context) (string, error) {
			entered <- work
			<-release
			defer close(finished)
			return "ok", work.Err()
		})
		done <- err
	}()
	work := <-entered
	if _, ok := work.Deadline(); !ok {
		t.Fatal("shared fetch unbounded")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if work.Err() != nil {
		t.Fatal("caller cancelled shared read")
	}
	close(release)
	<-finished
	if _, err := SharedFetch(context.Background(), 0, func(context.Context) (string, error) { t.Error("invalid budget fetched"); return "", nil }); err == nil {
		t.Fatal("zero budget accepted")
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := SharedFetch(ctx, time.Second, func(context.Context) (string, error) { t.Error("cancelled caller fetched"); return "", nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	v, err := SharedFetch(context.Background(), time.Second, func(context.Context) (string, error) { return "ok", nil })
	if v != "ok" || err != nil {
		t.Fatal(v, err)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
