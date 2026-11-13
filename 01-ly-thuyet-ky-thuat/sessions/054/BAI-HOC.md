# Session 054 — Tenant và capability routing

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt endpoint chọn provider đầu tiên với endpoint lấy mọi provider hỗ trợ. Khi viết ResolveFirst, bạn cần giữ đúng lựa chọn của tenant thay vì tự thêm fallback chỉ vì provider sau có khả năng xử lý.

## 2. Fundamental concepts

Một hệ thống nhiều khách hàng có thể dùng provider khác nhau cho mỗi tenant, tức nhóm khách hàng cần được tách dữ liệu. Ví dụ tenant a được cấu hình danh sách old rồi new. Capability là một khả năng cụ thể của provider, như đọc thiết bị; có provider đọc được nhưng không hỗ trợ reboot. Vì vậy, biết provider đã đăng ký chưa và biết nó hỗ trợ thao tác gì là hai câu hỏi khác nhau.

Resolver first coi provider đầu tiên là nơi phải thực hiện thao tác. Nếu old thiếu Reader thì nó báo lỗi, không tự chuyển sang new chỉ vì new đọc được. Resolver all phục vụ một mục đích khác: duyệt danh sách theo thứ tự và lấy các provider đáp ứng khả năng cần có. Hai cách này không thay thế nhau tùy tiện, vì fallback có thể làm request lấy dữ liệu từ nơi khác với lựa chọn của tenant.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Tenant và capability cùng tham gia chọn provider. Hãy hình dung việc chọn như một phép tra cứu có điều kiện rõ ràng, không phải fallback sang bất kỳ provider còn sống nào.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	names := []string{"old", "new"}
	canRead := map[string]bool{"new": true}
	fmt.Println("first:", canRead[names[0]])
	for _, name := range names {
		if canRead[name] {
			fmt.Println("all:", name)
		}
	}
}

// Output:
// first: false
// all: new
```

Chương trình cho thấy first trả false vì old không hỗ trợ đọc, trong khi all vẫn tìm được new. Nó chỉ minh họa cách lựa chọn, chưa xác thực tenant hoặc kiểm tra provider đã có credential đúng. Tenant dùng để định tuyến phải đến từ danh tính đã xác minh, không lấy thẳng header người gọi gửi vào. Type assertion cũng chỉ kiểm tra method của giá trị Go; constructor và test adapter vẫn phải kiểm tra cấu hình bên trong.

## 5. Why & Trade-offs

Capability routing giúp một endpoint chọn provider phù hợp với cấu hình của từng tenant mà không viết nhiều nhánh riêng trong handler. Tuy nhiên, nhóm phát triển phải quyết định endpoint muốn chọn một nơi cụ thể hay tổng hợp nhiều nơi, rồi giữ đúng lựa chọn đó trong resolver. Nếu đổi first thành all để tránh một lỗi, kết quả có thể thay cả nguồn dữ liệu lẫn thứ tự ghép dù code vẫn compile.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/ref/spec#Type_assertions).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ResolveFirst(names []string, providers map[string]any) (Reader, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ResolveFirst chỉ được xét provider đầu tiên, nên provider sau hỗ trợ Reader không phải lý do để fallback. Với ResolveAll có sẵn, bạn cần kiểm tra nó giữ thứ tự và bỏ provider thiếu hoặc không hỗ trợ theo đúng quy tắc của bài.
2. **Giải thích:** Provider đầu tiên không có Reader nhưng provider thứ hai có. Tại sao endpoint first-provider phải báo lỗi trong khi aggregate endpoint vẫn có thể thành công? Cho một ví dụ cụ thể và cách kiểm tra.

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

var ErrMissing = errors.New("provider missing")
var ErrCapability = errors.New("capability unsupported")

type Reader interface{ Read() string }
type Provider string

func (p Provider) Read() string { return string(p) }
func ResolveFirst(names []string, providers map[string]any) (Reader, error) {
	panic("exercise not implemented")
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

Hàm cần viết: `func ResolveFirst(names []string, providers map[string]any) (Reader, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Provider đầu tiên không có Reader nhưng provider thứ hai có. Tại sao endpoint first-provider phải báo lỗi trong khi aggregate endpoint vẫn có thể thành công?

Endpoint first đã chọn provider đầu làm nơi lấy dữ liệu, nên tự chạy provider thứ hai khi provider đầu thiếu Reader sẽ thay đổi lựa chọn của tenant. Vì vậy nó phải trả lỗi thay vì coi khả năng của provider sau là lý do fallback. Endpoint all có mục đích tổng hợp từ mọi provider hỗ trợ nên có thể bỏ phần tử không hỗ trợ theo quy tắc của nó.

Hai kết quả không mâu thuẫn nhau vì chúng trả lời hai yêu cầu khác nhau. Test cần đặt old không có Reader, new có Reader, rồi xác nhận first báo lỗi còn all giữ new đúng thứ tự. Cũng cần test trường hợp provider chưa đăng ký để không đánh đồng lỗi cấu hình với thiếu capability.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session054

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
