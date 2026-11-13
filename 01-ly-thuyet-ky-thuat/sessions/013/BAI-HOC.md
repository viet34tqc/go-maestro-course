# Session 013 — Constructors, encapsulation, DI và identity

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo bảng tra ID, từ chối ID trùng và truyền hàm lấy giờ để test.

## 2. Fundamental concepts

Trong Go, constructor là hàm khởi tạo thông thường, thường được đặt tên bắt đầu bằng New. Hàm này tập trung những việc cần làm trước khi đối tượng được dùng, như kiểm tra tham số và tạo map. Registry của bài là một bảng tra theo ID; việc giữ map trong trường riêng giúp bên ngoài phải đi qua Register để thêm dữ liệu theo cùng quy tắc.

Registry còn cần biết thời điểm một entry được tạo. Thay vì tự gọi time.Now ở mọi nơi, NewRegistry nhận một hàm lấy giờ từ bên gọi; cách truyền thành phần cần dùng từ ngoài vào này gọi là dependency injection. Khi chạy thật, bên gọi có thể truyền time.Now, còn khi test có thể truyền một hàm luôn trả cùng thời điểm để kiểm tra CreatedAt chính xác.

Ví dụ sau tách việc lấy giờ ra thành hàm clock và dùng nó khi thêm dữ liệu vào map. Clock cố định ở mốc Unix 0 nên mỗi lần chạy đều cho cùng kết quả. Chương trình chỉ minh họa mối quan hệ giữa ID, thời gian và phép tra bảng; các bước kiểm tra đầy đủ nằm trong lab.

## 3. Mental model

Constructor giống bước bàn giao một đối tượng đã có đủ dependencies để làm việc. ID() cho phép hỏi danh tính mà không mở quyền sửa field id; còn việc return pointer hay interface là hai quyết định riêng, cần giải thích riêng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	clock := func() time.Time { return time.Unix(0, 0).UTC() }
	entries := map[string]time.Time{}
	entries["router"] = clock()
	_, exists := entries["missing"]
	fmt.Println(entries["router"].Unix(), exists)
}

// Output:
// 0 false
```

Dữ liệu được thêm dưới key router có thời điểm Unix bằng 0, đúng với clock đã truyền. Phép tra missing trả false vì chưa có key ấy. Kết quả này cho thấy bạn có thể kiểm tra thời gian mà không cần sleep hoặc so sánh với một khoảng giờ xấp xỉ.

Đoạn tiếp theo tra lại key router đã được thêm ở ví dụ trước nên nhận true. Trong Register, chính phép tra tương tự được dùng trước khi ghi để phát hiện ID trùng. Bạn chạy đoạn này sau khi đã tạo entries trong main.

```go
_, exists := entries["router"]
fmt.Println(exists) // true; phải kiểm tra trước khi thêm ID trùng
```

## 5. Why & Trade-offs

Hàm khởi tạo cần từ chối clock nil để tránh đợi đến lúc đăng ký mới panic. Nó cũng cần tạo map trước lần ghi đầu và công bố rõ quy tắc ID trùng: bài này báo lỗi và giữ entry cũ. Một provider phải trả ID ổn định qua các lần gọi để bảng tra không thay đổi ý nghĩa.

Map giữ riêng không tự làm Registry an toàn khi nhiều goroutine cùng ghi. Nếu cần hỗ trợ đồng thời, phải bảo vệ cả bước kiểm tra trùng lẫn bước thêm bằng cùng một khóa, hoặc để một goroutine quản lý toàn bộ bảng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Function_declarations](https://go.dev/ref/spec#Function_declarations); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewRegistry, Register và Lookup. NewRegistry phải trả lỗi nếu clock là nil; Register phải trả lỗi nếu ID hoặc tên rỗng, hoặc nếu ID đã tồn tại. Khi gặp ID trùng, dữ liệu cũ cần được giữ nguyên thay vì bị ghi đè. CreatedAt của entry mới phải lấy từ clock đã được truyền vào, còn Lookup cần trả false khi không có ID.

   RegisterProvider nhận NamedProvider và lấy dữ liệu qua ID()/Name() thay vì truy cập các trường bên trong provider. Hàm này phải dùng cùng quy tắc từ chối ID trùng như Register. Nếu provider là interface nil, hàm cần trả lỗi vì không có thành phần để gọi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên dùng bảng tra toàn cục tự gọi time.Now? Nếu hai goroutine cùng Register một ID, bài này đang bảo đảm điều gì?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a04 contains an intentionally unfinished student exercise.
package a04

import (
	"time"
)

type Entry struct {
	Name      string
	CreatedAt time.Time
}
type Registry struct {
	clock   func() time.Time
	entries map[string]Entry
}

func NewRegistry(clock func() time.Time) (*Registry, error) {
	panic("exercise not implemented")
}
func (r *Registry) Register(id, name string) error {
	panic("exercise not implemented")
}
func (r *Registry) Lookup(id string) (Entry, bool) {
	panic("exercise not implemented")
}

// NamedProvider exposes stable registry identity without exposing provider storage.
type NamedProvider interface {
	ID() string
	Name() string
}
type provider struct {
	id   string
	name string
}

func (p *provider) ID() string   { return p.id }
func (p *provider) Name() string { return p.name }

var _ NamedProvider = (*provider)(nil)

func NewProvider(id, name string) NamedProvider { return &provider{id: id, name: name} }

func (r *Registry) RegisterProvider(p NamedProvider) error { panic("exercise not implemented") }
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

NewRegistry kiểm tra clock trước vì Register sẽ cần gọi hàm ấy để tạo CreatedAt. Nếu clock nil, lời giải trả nil cùng lỗi để bên gọi biết Registry chưa được tạo. Khi clock hợp lệ, hàm tạo map rỗng, lưu clock và trả con trỏ tới Registry đã sẵn sàng dùng.

Các hàm còn lại trong mã đầy đủ thực hiện cùng quy tắc: Register kiểm tra ID/tên rỗng và ID đã có trước khi ghi, Lookup trả thêm bool để phân biệt thiếu entry, còn RegisterProvider lấy ID và Name qua interface rồi gọi lại Register. Nhờ dùng chung đường ghi, RegisterProvider không vô tình bỏ qua quy tắc chống ID trùng.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func NewRegistry(clock func() time.Time) (*Registry, error) {
	if clock == nil {
		return nil, errors.New("clock required")
	}
	return &Registry{clock: clock, entries: make(map[string]Entry)}, nil
}
```

### Đáp án bài tập 2

Một registry toàn cục khiến các test hoặc thành phần dùng chung dữ liệu có thể ảnh hưởng nhau. Nếu nó tự lấy giờ thật, kết quả CreatedAt cũng phụ thuộc đúng thời điểm chạy test. Nhận clock từ ngoài giúp mỗi test chủ động chọn dữ liệu và kiểm tra kết quả ổn định.

Trong lab hiện tại, hai goroutine có thể cùng thấy ID chưa tồn tại nếu cùng gọi Register mà không được đồng bộ. Muốn nâng yêu cầu để cho phép việc đó, bạn phải khóa chung phần kiểm tra và ghi; chỉ khóa riêng từng thao tác chưa đủ ngăn hai lần đăng ký cùng vượt qua kiểm tra.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session013

go 1.25.0
```

#### `reference.go`

```go
package a04

import (
	"errors"
	"time"
)

type Entry struct {
	Name      string
	CreatedAt time.Time
}
type Registry struct {
	clock   func() time.Time
	entries map[string]Entry
}

func NewRegistry(clock func() time.Time) (*Registry, error) {
	if clock == nil {
		return nil, errors.New("clock required")
	}
	return &Registry{clock: clock, entries: make(map[string]Entry)}, nil
}
func (r *Registry) Register(id, name string) error {
	if id == "" || name == "" {
		return errors.New("id and name required")
	}
	if _, ok := r.entries[id]; ok {
		return errors.New("duplicate id")
	}
	r.entries[id] = Entry{Name: name, CreatedAt: r.clock()}
	return nil
}
func (r *Registry) Lookup(id string) (Entry, bool) { e, ok := r.entries[id]; return e, ok }

// NamedProvider exposes stable registry identity without exposing provider storage.
type NamedProvider interface {
	ID() string
	Name() string
}
type provider struct {
	id   string
	name string
}

func (p *provider) ID() string   { return p.id }
func (p *provider) Name() string { return p.name }

var _ NamedProvider = (*provider)(nil)

func NewProvider(id, name string) NamedProvider { return &provider{id: id, name: name} }

func (r *Registry) RegisterProvider(p NamedProvider) error {
	if p == nil {
		return errors.New("provider required")
	}
	return r.Register(p.ID(), p.Name())
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a04

import (
	"fmt"
	"testing"
	"time"
)

func TestRegistry(t *testing.T) {
	if _, err := NewRegistry(nil); err == nil {
		t.Fatal("nil dependency")
	}
	now := time.Unix(100, 0)
	r, err := NewRegistry(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Register("1", "edge"); err != nil {
		t.Fatal(err)
	}
	if err = r.Register("1", "other"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err = r.Register("", "x"); err == nil {
		t.Fatal("empty id")
	}
	e, ok := r.Lookup("1")
	if !ok || e.Name != "edge" || !e.CreatedAt.Equal(now) {
		t.Fatal(e, ok)
	}
	if _, ok = r.Lookup("missing"); ok {
		t.Fatal("missing id")
	}
}

func Example() {
	r, _ := NewRegistry(func() time.Time { return time.Unix(100, 0) })
	_ = r.Register("1", "edge")
	e, _ := r.Lookup("1")
	fmt.Println(e.Name, e.CreatedAt.Unix())
	// Output:
	// edge 100
}

func TestProviderIdentity(t *testing.T) {
	r, _ := NewRegistry(func() time.Time { return time.Unix(100, 0) })
	p := NewProvider("cc", "CloudCheck")
	if err := r.RegisterProvider(p); err != nil {
		t.Fatal(err)
	}
	e, ok := r.Lookup(p.ID())
	if !ok || e.Name != "CloudCheck" {
		t.Fatal(e, ok)
	}
	if err := r.RegisterProvider(p); err == nil {
		t.Fatal("duplicate identity")
	}
	if err := r.RegisterProvider(nil); err == nil {
		t.Fatal("nil provider")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
