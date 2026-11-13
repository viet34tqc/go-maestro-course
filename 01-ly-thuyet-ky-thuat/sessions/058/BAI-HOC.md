# Session 058 — Resilience và failure budgets

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ quyết định một lỗi có được thử lại dựa trên khả năng lặp an toàn của thao tác và số lần còn cho phép. Bạn cũng cần giải thích vì sao POST timeout không chứng minh upstream chưa thực hiện tác vụ.

## 2. Fundamental concepts

Bạn gửi POST tạo tác vụ provisioning, nhưng sau khi server nhận body thì đường mạng mất và client hết thời gian chờ. Client biết mình chưa nhận được response, nhưng chưa biết server đã tạo tác vụ hay chưa. Timeout chỉ giới hạn thời gian đợi, không xác nhận thao tác chưa xảy ra. Retry trong tình huống này có thể tạo tác vụ lần hai nếu server không có cách nhận ra hai request là cùng một yêu cầu.

Idempotency là khả năng lặp thao tác mà không tạo thêm tác dụng ngoài ý định đã định nghĩa. GET thường phù hợp để thử lại khi lỗi tạm thời, còn POST cần quy tắc riêng như idempotency key được server thực sự dùng để khử trùng. Một header tự đặt không đủ tạo ra bảo đảm đó. Mỗi lần thử còn phải nằm trong tổng deadline và số lần cho phép, để retry không kéo dài vô hạn hoặc làm upstream đang lỗi nhận thêm tải.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Mỗi retry tiêu thêm một phần ngân sách thời gian và capacity. Hãy tính từ deadline của caller ngược về từng attempt; lỗi kéo dài thường cần giảm áp lực thay vì tăng số lần gọi.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	retry := func(method string, enforcedKey bool, attempt int) bool {
		if attempt >= 3 {
			return false
		}
		return method == "GET" || enforcedKey
	}
	fmt.Println(retry("POST", false, 1))
	fmt.Println(retry("POST", true, 1))
	fmt.Println(retry("GET", false, 3))
}

// Output:
// false
// true
// false
```

Chương trình từ chối POST không có key được thực thi, nhưng cho phép POST khi đã giả định server khử trùng bằng key. GET ở lần thứ ba vẫn bị chặn vì đã hết số lần cho phép, cho thấy thao tác an toàn cũng không được retry vô hạn. Circuit breaker là cơ chế tạm ngừng gọi nơi đang lỗi, rồi cho ít cuộc gọi thử để xem đã hồi phục chưa. Nó bổ sung cho timeout và retry, chứ không thay thế việc xác định write có lặp an toàn hay không.

## 5. Why & Trade-offs

Timeout, retry và circuit breaker hữu ích khi upstream có thể chậm hoặc lỗi tạm thời, nhưng chúng phục vụ những mục tiêu khác nhau. Retry chỉ có ích khi thao tác lặp an toàn và nơi nhận còn khả năng xử lý; nếu không, nó có thể làm tăng tải hoặc lặp tác dụng phụ. Vì vậy người thiết kế cần chọn tổng thời gian, số lần thử và cách xử lý kết quả chưa xác định theo API cụ thể.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. GET có thể được thử lại khi lỗi tạm thời và còn số lần cho phép, nhưng POST có kết quả chưa xác định phải bị chặn nếu server không thực thi idempotency key. Khi đã có key được server khử trùng, hàm có thể cho thử lại theo điều kiện bài; hết budget hoặc lỗi lâu dài vẫn phải trả false.
2. **Giải thích:** POST provisioning timeout sau khi server nhận body. Có thể retry vì HTTP client báo context deadline exceeded không? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Failure struct{ Transient, OutcomeUnknown bool }

func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

var ErrCircuitOpen = errors.New("circuit open")

func main() { fmt.Println(ShouldRetry("POST", false, Failure{true, true}, 1, 3)) }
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

Hàm cần viết: `func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool {
	if attempt < 1 || attempt >= maxAttempts || !f.Transient {
		return false
	}
	safe := method == "GET" || method == "HEAD" || method == "PUT" || method == "DELETE"
	// The boolean asserts that the server enforces the key, not merely sends a header.
	if !safe && !idempotencyKey {
		return false
	}
	return true
}
```

ShouldRetry trả false khi attempt không hợp lệ, đã hết số lần hoặc lỗi không được phân loại tạm thời. Khi còn lượt, hàm mới xét thao tác có thể lặp an toàn theo method hoặc server có thực thi idempotency key hay không. Vì vậy một timeout không tự mở quyền retry cho POST. Cờ OutcomeUnknown nhắc về kết quả có thể đã ghi, còn điều cho phép thử lại phải đến từ bảo đảm của thao tác.


### Đáp án bài tập 2

**Tình huống:** POST provisioning timeout sau khi server nhận body. Có thể retry vì HTTP client báo context deadline exceeded không?

Không thể kết luận retry an toàn chỉ từ context deadline exceeded ở client. Upstream có thể đã nhận body, tạo tác vụ rồi mất response trên đường về, nên POST lần hai có nguy cơ tạo thêm tác vụ. Cần idempotency key được server thực thi hoặc operation ID để hỏi lại và xử lý kết quả chưa xác định.

Ngay cả khi đủ điều kiện thử lại, tổng thời gian và số attempts vẫn phải hữu hạn. Test quyết định cần chặn POST không có bảo đảm khử trùng, còn kiểm tra tác dụng thật cần mô phỏng việc server ghi xong nhưng response mất. Nếu dùng circuit breaker, chỉ cho ít cuộc gọi thử ở giai đoạn hồi phục để tránh đưa toàn bộ tải trở lại quá sớm.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session058

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Failure struct{ Transient, OutcomeUnknown bool }

func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool {
	if attempt < 1 || attempt >= maxAttempts || !f.Transient {
		return false
	}
	safe := method == "GET" || method == "HEAD" || method == "PUT" || method == "DELETE"
	// The boolean asserts that the server enforces the key, not merely sends a header.
	if !safe && !idempotencyKey {
		return false
	}
	return true
}

var ErrCircuitOpen = errors.New("circuit open")

func main() { fmt.Println(ShouldRetry("POST", false, Failure{true, true}, 1, 3)) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import "testing"
import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	cases := []struct {
		method       string
		key          bool
		failure      Failure
		attempt, max int
		want         bool
	}{
		{"GET", false, Failure{true, true}, 1, 3, true}, {"POST", false, Failure{true, true}, 1, 3, false},
		{"POST", true, Failure{true, true}, 1, 3, true}, {"GET", false, Failure{false, false}, 1, 3, false},
		{"GET", false, Failure{true, false}, 3, 3, false}, {"GET", false, Failure{true, false}, 0, 3, false},
	}
	for _, c := range cases {
		if got := ShouldRetry(c.method, c.key, c.failure, c.attempt, c.max); got != c.want {
			t.Fatalf("%+v got %v", c, got)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
