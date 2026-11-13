# Session 073 — gRPC services, metadata và interceptors

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu cách service được đăng ký và lỗi Go được đổi thành gRPC status mà client nhận. Qua MapError, bạn cần giữ mã lỗi đúng ngay cả khi adapter thêm bối cảnh bằng wrapping.

## 2. Fundamental concepts

Một adapter có thể không tìm thấy thiết bị và trả ErrMissing, rồi thêm bối cảnh bằng lỗi "lookup: missing" trước khi tới handler. Client gRPC vẫn cần nhận NotFound để biết tài nguyên không có, thay vì Internal khiến nó tưởng server bị hỏng. Vì vậy việc đổi lỗi Go sang gRPC status phải dựa vào nguyên nhân còn giữ bên trong, không chỉ so chuỗi thông báo. Bài này dùng Code là chuỗi để luyện quyết định trước khi dùng codes và status của gRPC thật.

Wrapping bằng %w giữ lỗi gốc, nên errors.Is có thể nhận ErrMissing qua một hoặc nhiều lớp bọc. Mapper cũng cần phân biệt deadline của thao tác với caller chủ động hủy, vì hai trạng thái này có mã khác nhau. Service gRPC phải được đăng ký bằng hàm generated trước khi server phục vụ; client gọi full method name gồm package, service và method. Metadata có thể mang trace hoặc credential, nhưng không tự đáng tin chỉ vì được truyền bằng gRPC.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

gRPC biến lời gọi thành request/response qua boundary mạng. Metadata, deadline và interceptor đều thuộc đường đi ấy; việc handler chạy đúng chưa nói lên identity hoặc cancellation đã được truyền đúng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	missing := errors.New("missing")
	err := fmt.Errorf("lookup: %w", missing)
	fmt.Println(err == missing)
	fmt.Println(errors.Is(err, missing))
}

// Output:
// false
// true
```

Phép so trực tiếp err==missing trả false vì wrapper là một giá trị lỗi khác. errors.Is đi qua wrapper nên trả true và cho mapper giữ mã NotFound đúng với nguyên nhân. Trong đường gọi thật, cần trả thông điệp công khai an toàn thay vì nguyên chuỗi lỗi database hoặc token upstream. Test bằng client gRPC còn giúp biết interceptor hoặc bước serialize có giữ mã lỗi hay đã biến nó thành Internal.

## 5. Why & Trade-offs

gRPC phù hợp khi cần lời gọi có schema rõ và truyền deadline qua các service. Để caller xử lý đúng, server phải đăng ký đúng service và giữ mã lỗi ổn định qua adapter cùng interceptor. Một lỗi bị đổi nhầm từ NotFound thành Internal có thể làm UI báo sai hoặc caller retry không cần thiết dù bản thân logic lookup không đổi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func MapError(ctx context.Context, err error) Code` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. MapError cần trả OK với lỗi nil, giữ NotFound cho ErrMissing đã wrap và dùng mã tương ứng cho deadline hoặc cancellation. Lỗi lạ chỉ được thành Internal với thông tin công khai an toàn, không làm lộ nội dung bí mật của lỗi gốc.
2. **Giải thích:** ErrMissing được wrap lại rồi bị đổi thành Internal. Nên bỏ wrapping ở handler hay sửa mapper? Vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Mapper dùng `if err==ErrMissing`. Adapter mới giữ lỗi gốc bằng `%w`, nhưng client bắt đầu nhận Internal. Sửa cách nhận lỗi thế nào mà vẫn giữ thông tin để debug? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type Code string

func MapError(ctx context.Context, err error) Code { panic("exercise not implemented") }
func main()                                        { fmt.Println(MapError(context.Background(), fmt.Errorf("lookup: %w", ErrMissing))) }

var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
)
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

Hàm cần viết: `func MapError(ctx context.Context, err error) Code`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func MapError(ctx context.Context, err error) Code {
	if err == nil {
		return "OK"
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "DeadlineExceeded"
	case errors.Is(err, context.Canceled):
		return "Canceled"
	case errors.Is(err, ErrMissing):
		return "NotFound"
	}
	if ctx.Err() != nil {
		return MapError(context.Background(), ctx.Err())
	}
	return "Internal"
}
```

MapError trả OK khi công việc không có lỗi theo quy tắc của lab. Với lỗi khác nil, errors.Is giúp nhận deadline, cancellation và ErrMissing dù adapter đã wrap bằng %w. Nếu nguyên nhân chưa khớp nhưng context đang lỗi, mapper phân loại theo context; những lỗi còn lại chỉ trở thành Internal. Cách này giữ mã công khai mà không đưa nguyên thông báo nhạy cảm của dependency cho client.


### Đáp án bài tập 2

**Câu hỏi:** Wrapped ErrMissing bị trả Internal; nên sửa handler bỏ wrapping hay sửa mapper?

Nên sửa mapper để nhận diện lỗi gốc bằng errors.Is, thay vì bắt handler bỏ bối cảnh wrapping. Sentinel ErrMissing đã có ý nghĩa NotFound thì thêm thông tin lookup không nên làm thay mã mà client nhận. Wrapping bằng %w vẫn giúp log chỉ ra bước nào lỗi mà không mất nguyên nhân bên trong.

Ở gRPC thật, mapper đổi sang status.Error với codes.NotFound cùng thông điệp công khai an toàn. Test lỗi gốc, lỗi đã wrap, deadline và lỗi lạ để kiểm tra từng nhánh. Gọi qua client còn giúp phát hiện interceptor hoặc lớp ngoài đổi mã dù unit test mapper đúng.

### Đáp án bài tập 3 — Đoán kết quả

```text
NotFound
```

fmt.Errorf dùng %w giữ ErrMissing trong chuỗi lỗi. errors.Is tìm được lỗi này, nên mapper trả NotFound.

### Đáp án bài tập 4 — Tìm lỗi

Dùng errors.Is(err, ErrMissing) trong mapper để nhận lỗi đã wrap. Giữ %w để không mất lỗi gốc. Test lỗi gốc và fmt.Errorf("lookup: %w", ErrMissing) đều trả NotFound, còn lỗi lạ trả Internal với thông báo an toàn.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session073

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

var ErrMissing = errors.New("missing")

type Code string

func MapError(ctx context.Context, err error) Code {
	if err == nil {
		return "OK"
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "DeadlineExceeded"
	case errors.Is(err, context.Canceled):
		return "Canceled"
	case errors.Is(err, ErrMissing):
		return "NotFound"
	}
	if ctx.Err() != nil {
		return MapError(context.Background(), ctx.Err())
	}
	return "Internal"
}
func main() { fmt.Println(MapError(context.Background(), fmt.Errorf("lookup: %w", ErrMissing))) }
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

func TestMapping(t *testing.T) {
	for _, x := range []struct {
		e error
		w Code
	}{{nil, "OK"}, {fmt.Errorf("wrapped: %w", ErrMissing), "NotFound"}, {context.DeadlineExceeded, "DeadlineExceeded"}, {context.Canceled, "Canceled"}, {errors.New("database password=secret"), "Internal"}} {
		if got := MapError(context.Background(), x.e); got != x.w {
			t.Fatal(got, x.w)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
