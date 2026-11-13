# Session 073 — Lời giải: gRPC services, metadata và interceptors

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func MapError(ctx context.Context, err error) Code`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Câu hỏi:** Wrapped ErrMissing bị trả Internal; nên sửa handler bỏ wrapping hay sửa mapper?

Nên sửa mapper để nhận diện lỗi gốc bằng errors.Is, thay vì bắt handler bỏ bối cảnh wrapping. Sentinel ErrMissing đã có ý nghĩa NotFound thì thêm thông tin lookup không nên làm thay mã mà client nhận. Wrapping bằng %w vẫn giúp log chỉ ra bước nào lỗi mà không mất nguyên nhân bên trong.

Ở gRPC thật, mapper đổi sang status.Error với codes.NotFound cùng thông điệp công khai an toàn. Test lỗi gốc, lỗi đã wrap, deadline và lỗi lạ để kiểm tra từng nhánh. Gọi qua client còn giúp phát hiện interceptor hoặc lớp ngoài đổi mã dù unit test mapper đúng.

## Đáp án bài tập 3 — Đoán kết quả

```text
NotFound
```

fmt.Errorf dùng %w giữ ErrMissing trong chuỗi lỗi. errors.Is tìm được lỗi này, nên mapper trả NotFound.

## Đáp án bài tập 4 — Tìm lỗi

Dùng errors.Is(err, ErrMissing) trong mapper để nhận lỗi đã wrap. Giữ %w để không mất lỗi gốc. Test lỗi gốc và fmt.Errorf("lookup: %w", ErrMissing) đều trả NotFound, còn lỗi lạ trả Internal với thông báo an toàn.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session073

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
