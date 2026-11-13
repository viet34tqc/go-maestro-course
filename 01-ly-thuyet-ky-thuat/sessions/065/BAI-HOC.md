# Session 065 — Structured upstream errors và semantic retry

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ đọc thông tin lỗi có cấu trúc qua các lớp wrapping để quyết định retry. Khi viết RetryUpstream, bạn cần giữ điều kiện lặp an toàn và số lần hữu hạn, thay vì suy ra quyết định chỉ từ HTTP status hoặc câu chữ trong lỗi.

## 2. Fundamental concepts

Khi một upstream trả lỗi, handler thường cần biết nhiều hơn một chuỗi mô tả: provider nào lỗi, mã lỗi nào ổn định và có nên thử lại không. Nếu adapter chỉ trả một chuỗi rồi handler tìm chữ "timeout", thay đổi thông báo có thể làm đổi quyết định của hệ thống. Lỗi có cấu trúc giữ các thông tin này trong những field có ý nghĩa rõ. Error string vẫn giúp người đọc log, nhưng không nên là dữ liệu chính để máy quyết định.

Wrapping bằng %w thêm bối cảnh mà vẫn giữ lỗi gốc bên trong để errors.Is hoặc errors.As tìm lại. Ngược lại, errors.New(err.Error()) chỉ tạo một lỗi mới có cùng chữ, làm mất chuỗi liên kết với kiểu lỗi cũ. Ví dụ HTTP 503 đi cùng code quota_exhausted có thể được adapter xác định là không retry; handler không nên bỏ quyết định đó rồi thử ba lần chỉ vì thấy 503. Với write chưa biết đã được ghi chưa, còn phải kiểm tra thao tác có lặp an toàn hay không.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Retry cần dựa trên ý nghĩa lỗi và tính an toàn của operation. HTTP status chỉ là một tín hiệu; timeout sau khi gửi một lệnh ghi không cho biết chắc upstream đã thực hiện hay chưa.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	type failure struct{ Retryable bool }
	_ = failure{}
	base := errors.New("quota exhausted")
	wrapped := fmt.Errorf("provider a: %w", base)
	fmt.Println(errors.Is(wrapped, base))
	fmt.Println(errors.Is(errors.New(wrapped.Error()), base))
}

// Output:
// true
// false
```

Chương trình tìm được lỗi gốc trong wrapper nên in true ở dòng đầu, nhưng không tìm được nó trong lỗi tạo lại từ chuỗi nên dòng sau là false. Hàm bài tập dùng errors.As để lấy kiểu lỗi và đọc Retryable qua lớp wrap, thay vì chỉ dùng errors.Is như ví dụ nhỏ. Retry còn phải nằm trong số lần và tổng deadline hữu hạn. Khi trả lỗi công khai, chỉ đưa mã và chi tiết an toàn; raw body của upstream có thể chứa token hoặc địa chỉ nội bộ.

## 5. Why & Trade-offs

Lỗi có cấu trúc hữu ích khi adapter, handler và lớp retry cùng cần hiểu một nguyên nhân upstream. Các tầng có thể thêm bối cảnh bằng wrapping mà vẫn giữ thông tin phân loại, nên không phải mỗi tầng tự đoán lại từ status. Khi trả lỗi ra ngoài, nhóm phát triển vẫn cần lọc chi tiết và chọn mã công khai để thông tin phục vụ debug không trở thành dữ liệu bí mật bị lộ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/go1.13-errors).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. RetryUpstream cần tìm được lỗi có kiểu qua wrapping bằng errors.As và chỉ cho thử lại khi thao tác lặp an toàn, còn số lần và lỗi cho phép retry. HTTP status hoặc chuỗi lỗi không được tự quyết định retry, còn lỗi có pointer typed nil không được làm hàm panic.
2. **Giải thích:** Adapter nhận 503 với business code quota_exhausted và policy không retry. Handler thấy 503 nên retry ba lần. Lỗi nơi hai phần trao đổi dữ liệu nằm ở đâu? Cho một ví dụ cụ thể và cách kiểm tra.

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

type UpstreamError struct {
	Provider, Code            string
	Status                    int
	Retryable, OutcomeUnknown bool
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s: %s (%d)", e.Provider, e.Code, e.Status)
}
func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool {
	panic("exercise not implemented")
}

func main() {
	err := fmt.Errorf("adapter: %w", &UpstreamError{"ao", "busy", 503, true, false})
	fmt.Println(RetryUpstream(err, true, 1, 3))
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

Hàm cần viết: `func RetryUpstream(err error, operationIdempotent bool, attempt, maxAttempts int) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Adapter nhận 503 với business code quota_exhausted và policy không retry. Handler thấy 503 nên retry ba lần. Lỗi nơi hai phần trao đổi dữ liệu nằm ở đâu?

Lỗi nằm ở chỗ handler bỏ thông tin mà adapter đã phân loại rồi suy đoán lại từ status. HTTP 503 không luôn có nghĩa lỗi tạm thời; code quota_exhausted có thể yêu cầu đợi kỳ quota mới hoặc báo người dùng. Retry ba lần ngay lúc đó vừa không giúp hoàn tất request vừa tăng thêm tải và số lần bị từ chối.

Giữ code và quyết định retry trong kiểu lỗi, rồi dùng errors.As để đọc lại sau khi wrap. Test 503 kèm quota_exhausted phải không retry theo policy đã biết. Với write có kết quả chưa xác định, dù lỗi được đánh dấu Retryable còn phải kiểm tra thao tác có lặp an toàn và còn budget hay không.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session065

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
