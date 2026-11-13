# Session 058 — Lời giải: Resilience và failure budgets

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func ShouldRetry(method string, idempotencyKey bool, f Failure, attempt, maxAttempts int) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Tình huống:** POST provisioning timeout sau khi server nhận body. Có thể retry vì HTTP client báo context deadline exceeded không?

Không thể kết luận retry an toàn chỉ từ context deadline exceeded ở client. Upstream có thể đã nhận body, tạo tác vụ rồi mất response trên đường về, nên POST lần hai có nguy cơ tạo thêm tác vụ. Cần idempotency key được server thực thi hoặc operation ID để hỏi lại và xử lý kết quả chưa xác định.

Ngay cả khi đủ điều kiện thử lại, tổng thời gian và số attempts vẫn phải hữu hạn. Test quyết định cần chặn POST không có bảo đảm khử trùng, còn kiểm tra tác dụng thật cần mô phỏng việc server ghi xong nhưng response mất. Nếu dùng circuit breaker, chỉ cho ít cuộc gọi thử ở giai đoạn hồi phục để tránh đưa toàn bộ tải trở lại quá sớm.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session058

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
