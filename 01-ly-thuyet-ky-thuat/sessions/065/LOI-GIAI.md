# Session 065 — Lời giải: Structured upstream errors và semantic retry

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool {
	if err == nil || !operationIdempotent || attempt < 1 || attempt >= maxAttempts {
		return false
	}
	var upstream *UpstreamError
	if !errors.As(err, &upstream) || upstream == nil {
		return false
	}
	return upstream.Retryable
}
```

RetryUpstream kiểm tra thao tác lặp an toàn và số lần còn lại trước khi cân nhắc thông tin lỗi. Sau đó errors.As tìm kiểu UpstreamError qua các lớp wrap để đọc quyết định Retryable mà adapter đã cung cấp. Hàm cũng kiểm tra pointer tìm được không phải typed nil trước khi truy cập field. Nhờ vậy HTTP status hoặc câu chữ trong Error không tự vượt qua các điều kiện an toàn của thao tác.


## Đáp án bài tập 2

**Tình huống:** Adapter nhận 503 với business code quota_exhausted và policy không retry. Handler thấy 503 nên retry ba lần. Lỗi nơi hai phần trao đổi dữ liệu nằm ở đâu?

Lỗi nằm ở chỗ handler bỏ thông tin mà adapter đã phân loại rồi suy đoán lại từ status. HTTP 503 không luôn có nghĩa lỗi tạm thời; code quota_exhausted có thể yêu cầu đợi kỳ quota mới hoặc báo người dùng. Retry ba lần ngay lúc đó vừa không giúp hoàn tất request vừa tăng thêm tải và số lần bị từ chối.

Giữ code và quyết định retry trong kiểu lỗi, rồi dùng errors.As để đọc lại sau khi wrap. Test 503 kèm quota_exhausted phải không retry theo policy đã biết. Với write có kết quả chưa xác định, dù lỗi được đánh dấu Retryable còn phải kiểm tra thao tác có lặp an toàn và còn budget hay không.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session065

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

type UpstreamError struct {
	Provider, Code            string
	Status                    int
	Retryable, OutcomeUnknown bool
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s: %s (%d)", e.Provider, e.Code, e.Status)
}
func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool {
	if err == nil || !operationIdempotent || attempt < 1 || attempt >= maxAttempts {
		return false
	}
	var upstream *UpstreamError
	if !errors.As(err, &upstream) || upstream == nil {
		return false
	}
	return upstream.Retryable
}

func main() {
	err := fmt.Errorf("adapter: %w", &UpstreamError{"ao", "busy", 503, true, false})
	fmt.Println(RetryUpstream(err, true, 1, 3))
}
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
	busy := fmt.Errorf("load: %w", &UpstreamError{"ao", "busy", 503, true, true})
	if !RetryUpstream(busy, true, 1, 3) {
		t.Fatal("wrapped transient lost")
	}
	if RetryUpstream(busy, false, 1, 3) || RetryUpstream(busy, true, 3, 3) {
		t.Fatal("unsafe retry")
	}
	permanent := &UpstreamError{"cc", "validation", 503, false, false}
	if RetryUpstream(permanent, true, 1, 3) {
		t.Fatal("status alone caused retry")
	}
	if RetryUpstream(errors.New("temporary busy 503"), true, 1, 3) || RetryUpstream(nil, true, 1, 3) {
		t.Fatal("unstructured error retried")
	}
	var typedNil *UpstreamError
	if RetryUpstream(typedNil, true, 1, 3) {
		t.Fatal("typed nil retry")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
