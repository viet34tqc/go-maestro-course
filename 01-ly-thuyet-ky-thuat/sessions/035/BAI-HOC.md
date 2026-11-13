# Session 035 — Resource ownership và graceful shutdown

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 030](../030/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Stop` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi service dừng, công việc đang chạy có thể vẫn cần kết nối hoặc tệp đang mở. Graceful shutdown là cách ngừng nhận việc mới, chờ phần việc cũ hoàn tất rồi mới giải phóng tài nguyên. Nếu đóng tài nguyên quá sớm, công việc cũ có thể lỗi giữa chừng.

Ví dụ đầu tập trung vào cleanup, tức bước đóng tài nguyên sau khi làm việc. Dùng defer giúp đặt trách nhiệm này ở một nơi, thay vì phải nhớ gọi nó trước từng return.

## 3. Mental model

Shutdown là một quy trình: ngừng nhận việc mới, chờ việc đã nhận, rồi đóng dependencies. Đóng database trước khi handlers xong có thể biến một lần deploy bình thường thành hàng loạt request lỗi.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func stop(work func() error, closeResource func()) error {
	defer closeResource()
	return work()
}
func main() {
	err := stop(func() error { return nil }, func() { fmt.Println("closed") })
	fmt.Println(err)
}

// Output:
// closed
// <nil>
```

Hàm stop nhận hai hàm: work làm công việc chính, còn closeResource đóng tài nguyên. Câu lệnh defer đăng ký bước đóng ngay khi stop bắt đầu, nhưng chỉ chạy khi stop chuẩn bị trả về. Vì thế main thấy dòng closed trước khi in giá trị lỗi nil.

Nếu work trả lỗi thì defer vẫn chạy, nên không bỏ quên tài nguyên trên đường lỗi. Lab Stop mở rộng ví dụ này: cleanup cũng có thể trả lỗi, và hàm phải giữ được cả lỗi công việc lẫn lỗi cleanup cho bên gọi.

Ví dụ thứ hai: Khi ctx đã hủy trước lúc Stop bắt đầu, drain không được gọi vì công việc không còn ngân sách chờ. Cleanup vẫn chạy để đóng tài nguyên. Nếu cả drain lẫn cleanup đều lỗi, errors.Join giữ cả hai nguyên nhân để bên gọi kiểm tra từng lỗi bằng errors.Is.

## 5. Why & Trade-offs

Context không thể ép một hàm bất kỳ dừng lại, nên drain phải tự dùng tín hiệu hủy hoặc API có hỗ trợ context. Stop chỉ có thể chờ drain kết thúc rồi cleanup theo đúng thứ tự. Nếu thư viện không hỗ trợ hủy, cần cơ chế dừng riêng của nó; tạo thêm goroutine rồi bỏ đi không giải quyết được trách nhiệm đóng tài nguyên.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/net/http#Server.Shutdown)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error)
```

Hãy giữ các hành vi sau khi triển khai:

- Cleanup phải được gọi đúng một lần dù Stop trả ở nhánh nào. Nếu cleanup lỗi, bên gọi vẫn phải tìm được lỗi ấy bằng errors.Is, kể cả khi drain cũng lỗi.
- Nếu ctx đã hết hạn hoặc bị hủy trước bước drain, không gọi drain nhưng vẫn thực hiện cleanup.
- Nếu có gọi drain, truyền chính ctx nhận được và yêu cầu drain hợp tác khi hủy. Sau khi drain trả nil, Stop vẫn phải trả lỗi context nếu thời hạn đã hết.
- Cleanup phải tự có giới hạn và không chờ vô hạn, vì chữ ký của callback này không nhận context.


#### Bài tập 2 — Giải thích

Vì sao không tạo goroutine chạy drain rồi trả về khi timer hết? Cleanup nên dùng request context hay thời hạn riêng cho shutdown?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../035/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if err := drain(ctx); err != nil {
	return err
}
return cleanup()
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"context"
	"fmt"
)

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	panic("exercise not implemented")
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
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
func Stop(ctx context.Context,drain func(context.Context)error,cleanup func()error)(err error)
```

Dùng biến trả về err có tên để defer có thể bổ sung lỗi cleanup trước khi hàm trả hẳn. Đặt defer gọi cleanup ở đầu, rồi gộp lỗi cleanup với err bằng errors.Join. Như vậy mọi đường return đều đóng đúng một lần và errors.Is vẫn tìm được từng nguyên nhân.

Trước khi drain, kiểm tra ctx.Err để bỏ qua bước chờ khi ngân sách đã hết. Nếu context còn dùng được, gọi drain bằng chính ctx đó. Sau khi drain trả về, kiểm tra ctx.Err lần nữa và gộp thêm lỗi context khi cần; callback trả nil không thể biến một lần shutdown đã quá hạn thành thành công.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b05
```

### Đáp án bài tập 2

Chạy drain trong goroutine rồi return khi timer hết không khiến goroutine tự dừng. Nó có thể vẫn sử dụng tài nguyên mà cleanup vừa đóng, nên cách này dễ tạo lỗi vòng đời hoặc bỏ lại công việc nền.

Hãy yêu cầu drain hợp tác với context và chờ nó hoàn tất trước khi đóng tài nguyên. Shutdown nên có ngân sách riêng, vì request context thường đã hủy. Cleanup không nhận context trong chữ ký này, nên bản thân nó phải có cách kết thúc trong thời gian hữu hạn.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
closed
<nil>
```

defer chạy closeResource trước khi stop trả hẳn về main, nên closed xuất hiện trước dòng in lỗi nil.

### Đáp án tìm và sửa lỗi

Nếu drain lỗi, return chạy trước cleanup nên tài nguyên bị bỏ quên. Đưa cleanup vào defer và gộp lỗi bằng errors.Join thay vì chỉ chạy ở cuối nhánh thành công. Test cho cả hai callback lỗi, kiểm tra cleanup gọi đúng một lần và errors.Is nhận ra cả hai lỗi.

Bạn có thể đối chiếu [bài học](../035/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session035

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

// Drain must return when ctx is done. Cleanup is bounded and nonblocking.
func Stop(ctx context.Context, drain func(context.Context) error, cleanup func() error) (err error) {
	defer func() { err = errors.Join(err, cleanup()) }()
	if err = ctx.Err(); err != nil {
		return err
	}
	err = drain(ctx)
	if ctx.Err() != nil {
		err = errors.Join(err, ctx.Err())
	}
	return err
}
func main() {
	err := Stop(context.Background(), func(context.Context) error { return nil }, func() error { fmt.Println("closed"); return nil })
	fmt.Println(err)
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
	"testing"
	"time"
)

func TestStop(t *testing.T) {
	cleanupErr := errors.New("close failed")
	closed := 0
	drained := false
	err := Stop(context.Background(), func(context.Context) error { drained = true; return nil }, func() error { closed++; return cleanupErr })
	if !drained || closed != 1 || !errors.Is(err, cleanupErr) {
		t.Fatalf("cleanup %v %d %v", drained, closed, err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	err = Stop(ctx, func(context.Context) error { t.Fatal("drain called after deadline"); return nil }, func() error { closed++; return nil })
	if !errors.Is(err, context.DeadlineExceeded) || closed != 2 {
		t.Fatalf("deadline %v close=%d", err, closed)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	entered := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- Stop(ctx2, func(c context.Context) error { close(entered); <-c.Done(); return c.Err() }, func() error { return nil })
	}()
	<-entered
	cancel2()
	if !errors.Is(<-done, context.Canceled) {
		t.Fatal("cancellation lost")
	}
}

func TestStopJoinsCauses(t *testing.T) {
	drainErr := errors.New("drain failed")
	cleanupErr := errors.New("cleanup failed")
	err := Stop(context.Background(), func(context.Context) error { return drainErr }, func() error { return cleanupErr })
	if !errors.Is(err, drainErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("lost causes: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = Stop(ctx, func(context.Context) error { cancel(); return nil }, func() error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("callback concealed cancellation: %v", err)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
