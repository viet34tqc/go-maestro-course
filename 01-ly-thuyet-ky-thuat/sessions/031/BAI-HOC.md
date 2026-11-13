# Session 031 — Context fundamentals và propagation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 028](../028/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `ResolveTenant` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Giả sử một HTTP request gọi xuống DB để tìm cấu hình của khách hàng. Trong lúc DB còn làm việc, người dùng đóng kết nối hoặc thời gian cho phép đã hết. Các tầng xử lý cần biết việc đó để ngừng chờ và giải phóng tài nguyên. Context là đối tượng Go dùng để truyền thời hạn cùng tín hiệu hủy xuyên suốt công việc này.

Khi tạo context con từ context cha, ta giữ được tín hiệu hủy của cha và có thể đặt thêm thời hạn ngắn hơn. Điều này giúp từng tầng có một giới hạn thời gian riêng mà vẫn tuân theo giới hạn chung của request. Trong ví dụ dưới đây, hãy quan sát điều xảy ra với cả hai context khi gọi `cancelParent`.

## 3. Mental model

Context là tín hiệu cho một cây công việc rằng nên dừng hoặc đã hết thời gian. Nó không cưỡng ép dừng goroutine; từng thao tác phải nhận và kiểm tra tín hiệu đó.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	parent, cancelParent := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(parent, 250*time.Millisecond)
	defer cancelChild()
	cancelParent()
	fmt.Println(parent.Err())
	fmt.Println(child.Err())
}

// Output:
// context canceled
// context canceled
```

`context.WithCancel` tạo `parent` và hàm `cancelParent` để báo hủy nó. `context.WithTimeout` lấy `parent` làm cha của `child`, đồng thời đặt giới hạn 250ms cho công việc con. `defer cancelChild()` bảo đảm tài nguyên dành cho context con được giải phóng khi `main` kết thúc, kể cả khi công việc hoàn tất sớm.

Khi `cancelParent()` chạy, tín hiệu hủy truyền tới `child`; chương trình không cần chờ hết 250ms. Vì thế cả `parent.Err()` lẫn `child.Err()` đều trả `context canceled`, đúng như hai dòng kết quả. Tuy nhiên, context chỉ báo rằng công việc nên dừng: hàm đang chạy vẫn phải chủ động kiểm tra hoặc gọi API có hỗ trợ context.

Lookup là hàm tra cứu được truyền vào để thực hiện công việc ở tầng dưới. Tenant là phạm vi khách hàng mà request đang xử lý.

Ví dụ thứ hai: Nếu request chỉ còn 50ms nhưng tầng lookup đặt timeout 250ms, context con vẫn hết hạn ở mốc 50ms của cha. Trong lab, WithTenant lưu tenant bằng kiểu key riêng; ResolveTenant đọc lại rồi truyền giá trị cho lookup. Context values phù hợp với dữ liệu đi theo request, không phải nơi thay thế mọi tham số nghiệp vụ hoặc toàn bộ cấu hình.

## 5. Why & Trade-offs

Khi viết handler, lấy context từ r.Context() rồi truyền tiếp qua các tầng. Tạo context.Background() ở giữa sẽ cắt liên hệ với request ban đầu, khiến công việc không còn nhận được tín hiệu client ngắt kết nối. Callback phải chủ động sử dụng ctx, chẳng hạn gọi QueryContext hoặc theo dõi ctx.Done; context không tự giết goroutine.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/context)
- [Tài liệu chính thức 2](https://go.dev/blog/context)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu ctx đã bị hủy hoặc hết hạn trước khi hàm bắt đầu, trả lỗi context và không gọi lookup.
- Lấy tenant từ context để kiểm tra; tenant rỗng hoặc chỉ có khoảng trắng phải trả ErrTenant. Khi tenant hợp lệ mà lookup là nil, trả lỗi thay vì gọi một hàm nil.
- Tạo context con từ ctx với thời hạn tối đa 250ms; nếu cha có thời hạn ngắn hơn thì phải tuân theo mốc đó. Truyền tenant nguyên giá trị cho lookup.
- Nếu lookup lỗi, bên gọi vẫn nhận ra lỗi gốc qua errors.Is. Sau khi lookup trả nil, kiểm tra context con trước khi trả thành công. Luôn gọi cancel để giải phóng tài nguyên của context con.


#### Bài tập 2 — Giải thích

Nếu thay r.Context() bằng context.Background() trước khi gọi DB, điều gì xảy ra khi client ngắt kết nối? Kiểm tra việc truyền tín hiệu hủy thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../031/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
ctx, cancel := context.WithCancel(WithTenant(context.Background(), "a"))
cancel()
calls := 0
_, err := ResolveTenant(ctx, func(context.Context, string) (string, error) { calls++; return "ok", nil })
fmt.Println(calls, errors.Is(err, context.Canceled))
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	_, _ = ResolveTenant(WithTenant(ctx, "a"), lookup)
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	ctx := WithTenant(context.Background(), "demo")
	name, err := ResolveTenant(ctx, func(ctx context.Context, tenant string) (string, error) { return "tenant:" + tenant, ctx.Err() })
	fmt.Println(name, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
	_ = time.Second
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func ResolveTenant(ctx context.Context, lookup func(context.Context, string) (string, error)) (string, error)
```

Trong `ResolveTenant`, trước hết đọc `ctx.Err()`. Nếu context đã hủy hoặc hết hạn, trả ngay lỗi đó để không khởi động thêm một lần lookup không còn cần thiết. Sau đó lấy tenant từ context bằng kiểu key mà `WithTenant` sử dụng. Dùng `strings.TrimSpace` để kiểm tra tenant có rỗng hay không, nhưng giữ nguyên chuỗi tenant khi truyền cho lookup. Tenant không hợp lệ trả `ErrTenant`; nếu tenant hợp lệ mà `lookup` là nil thì trả lỗi riêng thay vì gọi một hàm nil.

Khi dữ liệu đầu vào đã hợp lệ, tạo `child` bằng `context.WithTimeout(ctx, 250*time.Millisecond)` và đặt `defer cancel()` ngay sau đó. Gọi `lookup(child, tenant)`: lookup nhận cả thời hạn còn lại lẫn đúng tenant ban đầu. Nếu lookup lỗi, bọc lỗi bằng `%w` để `errors.Is` của bên gọi vẫn nhận ra nguyên nhân. Nếu lookup trả nil, còn phải xét `child.Err()` trước khi trả thành công, vì thời hạn có thể đã hết trong lúc lookup làm việc.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b14
```

### Đáp án bài tập 2

Handler nên dùng `r.Context()` làm context cha và truyền nó tiếp qua `ResolveTenant` tới lời gọi DB. Nếu thay bằng `context.Background()`, công việc DB bị tách khỏi request: client ngắt kết nối thì context mới này vẫn chưa bị hủy. Hệ quả là server có thể tiếp tục chờ hoặc xử lý một yêu cầu mà không còn ai nhận kết quả.

Để kiểm tra, tạo context có thể hủy, hủy nó trước khi gọi `ResolveTenant`, rồi dùng lookup giả để đếm số lần được gọi. Kết quả phải là 0 lần gọi và lỗi khớp `context.Canceled`. Một test khác có thể để lookup kiểm tra tenant cùng deadline mà nó nhận được. Những test này kiểm tra việc truyền context; chúng không làm một callback bỏ qua context tự động dừng lại.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `0 true`.

Lookup chưa được gọi lần nào nên calls bằng 0. ResolveTenant thấy ctx đã hủy ở kiểm tra đầu tiên và trả lỗi mà errors.Is nhận ra là context.Canceled.

### Đáp án tìm và sửa lỗi

Trong handler, dòng tạo context.Background() là chỗ làm mất liên hệ với request. Lấy r.Context() rồi truyền context đó qua WithTenant tới ResolveTenant. Dùng request có thể hủy và lookup giả quan sát ctx.Done() để xác nhận tín hiệu vẫn tới tầng dưới; lý do cần giữ liên hệ này đã được giải thích ở bài tập 2.

Bạn có thể đối chiếu [bài học](../031/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session031

go 1.25.0
```

#### `main.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
