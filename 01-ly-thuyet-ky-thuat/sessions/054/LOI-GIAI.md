# Session 054 — Lời giải: Tenant và capability routing

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func ResolveFirst(names []string, providers map[string]any) (Reader, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func ResolveFirst(names []string, providers map[string]any) (Reader, error) {
	if len(names) == 0 {
		return nil, ErrMissing
	}
	p, ok := providers[names[0]]
	if !ok {
		return nil, ErrMissing
	}
	r, ok := p.(Reader)
	if !ok {
		return nil, ErrCapability
	}
	return r, nil
}
```

ResolveFirst chỉ tra tên đầu tiên sau khi xác nhận danh sách không rỗng. Nếu registry thiếu tên đó, hàm trả lỗi thiếu provider; nếu giá trị tồn tại nhưng không thực hiện Reader, nó trả lỗi thiếu khả năng. Hàm không đi tiếp tới tên sau vì endpoint đã chọn chính sách first. Khi đối chiếu ResolveAll, bạn sẽ thấy nó được phép duyệt và giữ những provider hỗ trợ theo thứ tự cấu hình.


## Đáp án bài tập 2

**Tình huống:** Provider đầu tiên không có Reader nhưng provider thứ hai có. Tại sao endpoint first-provider phải báo lỗi trong khi aggregate endpoint vẫn có thể thành công?

Endpoint first đã chọn provider đầu làm nơi lấy dữ liệu, nên tự chạy provider thứ hai khi provider đầu thiếu Reader sẽ thay đổi lựa chọn của tenant. Vì vậy nó phải trả lỗi thay vì coi khả năng của provider sau là lý do fallback. Endpoint all có mục đích tổng hợp từ mọi provider hỗ trợ nên có thể bỏ phần tử không hỗ trợ theo quy tắc của nó.

Hai kết quả không mâu thuẫn nhau vì chúng trả lời hai yêu cầu khác nhau. Test cần đặt old không có Reader, new có Reader, rồi xác nhận first báo lỗi còn all giữ new đúng thứ tự. Cũng cần test trường hợp provider chưa đăng ký để không đánh đồng lỗi cấu hình với thiếu capability.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session054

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

var ErrMissing = errors.New("provider missing")
var ErrCapability = errors.New("capability unsupported")

type Reader interface{ Read() string }
type Provider string

func (p Provider) Read() string { return string(p) }
func ResolveFirst(names []string, providers map[string]any) (Reader, error) {
	if len(names) == 0 {
		return nil, ErrMissing
	}
	p, ok := providers[names[0]]
	if !ok {
		return nil, ErrMissing
	}
	r, ok := p.(Reader)
	if !ok {
		return nil, ErrCapability
	}
	return r, nil
}
func ResolveAll(names []string, providers map[string]any) ([]Reader, error) {
	out := []Reader{}
	registered := false
	for _, name := range names {
		p, ok := providers[name]
		if !ok {
			continue
		}
		registered = true
		if r, ok := p.(Reader); ok {
			out = append(out, r)
		}
	}
	if !registered {
		return nil, ErrMissing
	}
	if len(out) == 0 {
		return nil, ErrCapability
	}
	return out, nil
}

func main() {
	r, err := ResolveFirst([]string{"ao"}, map[string]any{"ao": Provider("AO")})
	fmt.Println(r.Read(), err)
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
	ps := map[string]any{"bad": 1, "ao": Provider("A"), "cc": Provider("C")}
	if _, err := ResolveFirst([]string{"missing", "ao"}, ps); !errors.Is(err, ErrMissing) {
		t.Fatal("unexpected fallback", err)
	}
	if _, err := ResolveFirst([]string{"bad", "ao"}, ps); !errors.Is(err, ErrCapability) {
		t.Fatal("capability fallback", err)
	}
	r, err := ResolveFirst([]string{"cc", "ao"}, ps)
	if err != nil || r.Read() != "C" {
		t.Fatal(r, err)
	}
	if _, err := ResolveFirst(nil, ps); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
	all, err := ResolveAll([]string{"bad", "missing", "ao", "cc"}, ps)
	if err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
