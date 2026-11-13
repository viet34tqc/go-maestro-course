# Session 031 — Lời giải: Context fundamentals và propagation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error)
```

Trong `ResolveTenant`, trước hết đọc `ctx.Err()`. Nếu context đã hủy hoặc hết hạn, trả ngay lỗi đó để không khởi động thêm một lần lookup không còn cần thiết. Sau đó lấy tenant từ context bằng kiểu key mà `WithTenant` sử dụng. Dùng `strings.TrimSpace` để kiểm tra tenant có rỗng hay không, nhưng giữ nguyên chuỗi tenant khi truyền cho lookup. Tenant không hợp lệ trả `ErrTenant`; nếu tenant hợp lệ mà `lookup` là nil thì trả lỗi riêng thay vì gọi một hàm nil.

Khi dữ liệu đầu vào đã hợp lệ, tạo `child` bằng `context.WithTimeout(ctx, 250*time.Millisecond)` và đặt `defer cancel()` ngay sau đó. Gọi `lookup(child, tenant)`: lookup nhận cả thời hạn còn lại lẫn đúng tenant ban đầu. Nếu lookup lỗi, bọc lỗi bằng `%w` để `errors.Is` của bên gọi vẫn nhận ra nguyên nhân. Nếu lookup trả nil, còn phải xét `child.Err()` trước khi trả thành công, vì thời hạn có thể đã hết trong lúc lookup làm việc.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b14
```

## Đáp án bài tập 2

Handler nên dùng `r.Context()` làm context cha và truyền nó tiếp qua `ResolveTenant` tới lời gọi DB. Nếu thay bằng `context.Background()`, công việc DB bị tách khỏi request: client ngắt kết nối thì context mới này vẫn chưa bị hủy. Hệ quả là server có thể tiếp tục chờ hoặc xử lý một yêu cầu mà không còn ai nhận kết quả.

Để kiểm tra, tạo context có thể hủy, hủy nó trước khi gọi `ResolveTenant`, rồi dùng lookup giả để đếm số lần được gọi. Kết quả phải là 0 lần gọi và lỗi khớp `context.Canceled`. Một test khác có thể để lookup kiểm tra tenant cùng deadline mà nó nhận được. Những test này kiểm tra việc truyền context; chúng không làm một callback bỏ qua context tự động dừng lại.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `0 true`.

Lookup chưa được gọi lần nào nên calls bằng 0. ResolveTenant thấy ctx đã hủy ở kiểm tra đầu tiên và trả lỗi mà errors.Is nhận ra là context.Canceled.

## Đáp án tìm và sửa lỗi

Trong handler, dòng tạo context.Background() là chỗ làm mất liên hệ với request. Lấy r.Context() rồi truyền context đó qua WithTenant tới ResolveTenant. Dùng request có thể hủy và lookup giả quan sát ctx.Done() để xác nhận tín hiệu vẫn tới tầng dưới; lý do cần giữ liên hệ này đã được giải thích ở bài tập 2.

Bạn có thể đối chiếu [bài học](../031/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session031

go 1.25.0
```

### `main.go`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type tenantKey struct{}

func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

var ErrTenant = errors.New("tenant required")

func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tenant, _ := ctx.Value(tenantKey{}).(string)
	if strings.TrimSpace(tenant) == "" {
		return "", ErrTenant
	}
	if lookup == nil {
		return "", errors.New("lookup required")
	}
	child, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	result, err := lookup(child, tenant)
	if err != nil {
		return "", fmt.Errorf("resolve tenant: %w", err)
	}
	if err := child.Err(); err != nil {
		return "", err
	}
	return result, nil
}

func main() {
	ctx := WithTenant(context.Background(), "demo")
	name, err := ResolveTenant(ctx, func(ctx context.Context, tenant string) (string, error) { return "tenant:" + tenant, ctx.Err() })
	fmt.Println(name, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestResolveTenant(t *testing.T) {
	ctx := WithTenant(context.Background(), "acme")
	got, err := ResolveTenant(ctx, func(child context.Context, tenant string) (string, error) {
		if tenant != "acme" || child.Value(tenantKey{}) != "acme" {
			t.Fatal("lost value")
		}
		if _, ok := child.Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		return "ok", nil
	})
	if got != "ok" || err != nil {
		t.Fatalf("%q %v", got, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	calls := 0
	_, err = ResolveTenant(canceled, func(context.Context, string) (string, error) { calls++; return "", nil })
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal(err, calls)
	}
	_, err = ResolveTenant(context.Background(), nil)
	if !errors.Is(err, ErrTenant) {
		t.Fatal(err)
	}
	boom := errors.New("upstream")
	_, err = ResolveTenant(ctx, func(context.Context, string) (string, error) { return "", boom })
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	parent, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()
	_, err = ResolveTenant(parent, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	_, err = ResolveTenant(ctx, nil)
	if err == nil {
		t.Fatal("nil dependency")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
