# Session 068 — Realtime connection lifecycle

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết Forward để pump giữ thứ tự event và thoát được khi người nhận ngừng đọc. Bạn cần xác định phía nào đóng từng channel và vì sao hủy context phải được kiểm tra cả ở bước gửi.

## 2. Fundamental concepts

Một kết nối realtime thường có goroutine nhận event từ phía backend rồi chuyển tới browser. Nếu browser ngừng đọc, goroutine có thể kẹt ở lệnh gửi dù toàn bộ request đã bị hủy. Pump là vòng lặp trung chuyển dữ liệu đó, và vòng đời của nó phải gắn với việc mở, sử dụng rồi đóng kết nối. Chỉ kiểm tra context trước khi nhận input chưa đủ, vì nó còn có thể bị kẹt ở bước gửi output.

Hàm Forward dùng select ở cả lúc chờ input lẫn lúc gửi output để luôn có đường thoát qua ctx.Done. Producer là phía gửi vào input nên chịu trách nhiệm đóng input khi hết dữ liệu, còn Forward đóng output sau khi nó ngừng gửi. Receiver không tự đóng channel còn có sender đang hoạt động, vì sender có thể panic khi gửi vào channel đã đóng. Khi tích hợp connection thật, còn cần đóng tài nguyên và đợi các pump thoát thay vì chỉ gọi cancel rồi bỏ đi.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Realtime connection là một state machine có kết nối, mất kết nối và nối lại. Subscription, timer và callbacks phải gắn với đúng lần kết nối để callback cũ không sửa state của lần mới.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan string)
	cancel()
	select {
	case out <- "event":
		fmt.Println("sent")
	case <-ctx.Done():
		fmt.Println("stopped")
	}
}

// Output:
// stopped
```

Chương trình tạo output không có người nhận, nhưng đã hủy context trước khi thử gửi nên nhánh stopped được chọn. Kết quả này cho thấy cancel có thể giải phóng một lệnh gửi đang chờ, không có nghĩa channel tự cung cấp mọi tính năng realtime. Thứ tự event trong process chưa bảo đảm browser nhận lại đủ dữ liệu sau reconnect. WebSocket framing, heartbeat, lưu event và resume cần protocol và kiểm tra riêng.

## 5. Why & Trade-offs

Pump có đường hủy ở cả bước nhận lẫn bước gửi phù hợp với stream sống lâu và client có thể rời đi bất kỳ lúc nào. Khi connection đóng, service cần biết các pump đã thoát trước khi dọn tài nguyên mà chúng còn dùng. Nếu sản phẩm cần nhận lại event sau reconnect, phải thiết kế thêm cách lưu và đánh dấu vị trí đã nhận; một channel có thứ tự trong process chưa đáp ứng yêu cầu đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/pipelines).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Forward(ctx context.Context, in <-chan string, out chan<- string) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Forward cần giữ thứ tự event và đóng output khi input đã kết thúc. Nếu không có người đọc output, việc hủy context phải giúp lời gọi đang chờ gửi thoát thay vì giữ goroutine mãi.
2. **Giải thích:** Downstream ngừng đọc trong lúc pump đang gửi. Cancel có giải phóng goroutine không? Ai đóng output và ai đóng input? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

// Forward models a stream pump, not WebSocket framing or reconnect delivery.
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	panic("exercise not implemented")
}

func main() {
	in := make(chan string, 1)
	out := make(chan string, 1)
	in <- "event"
	close(in)
	err := Forward(context.Background(), in, out)
	fmt.Println(<-out, err)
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

Hàm cần viết: `func Forward(ctx context.Context, in <-chan string, out chan<- string) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	defer close(out)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case v, ok := <-in:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- v:
			}
		}
	}
}
```

Forward đóng output bằng defer vì nó là phía gửi duy nhất và cần kết thúc channel trên mọi đường thoát. Trong vòng lặp, cả lúc chờ input lẫn lúc gửi value đều có nhánh ctx.Done, nên downstream biến mất không làm goroutine mắc mãi ở bước gửi. Khi input đóng bình thường, hàm kết thúc không lỗi sau những value đã nhận. Producer vẫn chịu trách nhiệm đóng input; Forward không đóng channel thuộc phía gửi khác.


### Đáp án bài tập 2

**Tình huống:** Downstream ngừng đọc trong lúc pump đang gửi. Cancel có giải phóng goroutine không? Ai đóng output và ai đóng input?

Cancel có thể giải phóng pump nếu lệnh gửi cũng nằm trong select cùng ctx.Done. Khi downstream không đọc nữa, nhánh gửi không sẵn sàng nhưng nhánh hủy vẫn giúp hàm thoát. Chỉ kiểm tra context ở đầu vòng lặp sẽ không đủ nếu sau đó hàm kẹt ở một lệnh gửi thông thường.

Producer đóng input khi không còn gửi dữ liệu, còn pump là sender của output nên đóng output sau khi nó dừng. Receiver không tự đóng channel mà bên khác vẫn có thể gửi vào. Test nên để output không có consumer, gọi cancel rồi đợi tín hiệu pump đã kết thúc; như vậy kiểm tra được việc giải phóng mà không dựa vào sleep.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session068

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"context"
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

// Forward models a stream pump, not WebSocket framing or reconnect delivery.
func Forward(ctx context.Context, in <-chan string, out chan<- string) error {
	defer close(out)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case v, ok := <-in:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- v:
			}
		}
	}
}

func main() {
	in := make(chan string, 1)
	out := make(chan string, 1)
	in <- "event"
	close(in)
	err := Forward(context.Background(), in, out)
	fmt.Println(<-out, err)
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
	"fmt"
)

var (
	_ = context.Background
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	in := make(chan string, 2)
	out := make(chan string, 2)
	in <- "a"
	in <- "b"
	close(in)
	if err := Forward(context.Background(), in, out); err != nil {
		t.Fatal(err)
	}
	if <-out != "a" || <-out != "b" {
		t.Fatal("order")
	}
	if _, ok := <-out; ok {
		t.Fatal("out not closed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	blocked := make(chan string)
	src := make(chan string, 1)
	src <- "x"
	done := make(chan error, 1)
	go func() { done <- Forward(ctx, src, blocked) }()
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
	if _, ok := <-blocked; ok {
		t.Fatal("closed output expected")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
