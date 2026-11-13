# Session 013 — Lời giải: Constructors, encapsulation, DI và identity

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Một registry toàn cục khiến các test hoặc thành phần dùng chung dữ liệu có thể ảnh hưởng nhau. Nếu nó tự lấy giờ thật, kết quả CreatedAt cũng phụ thuộc đúng thời điểm chạy test. Nhận clock từ ngoài giúp mỗi test chủ động chọn dữ liệu và kiểm tra kết quả ổn định.

Trong lab hiện tại, hai goroutine có thể cùng thấy ID chưa tồn tại nếu cùng gọi Register mà không được đồng bộ. Muốn nâng yêu cầu để cho phép việc đó, bạn phải khóa chung phần kiểm tra và ghi; chỉ khóa riêng từng thao tác chưa đủ ngăn hai lần đăng ký cùng vượt qua kiểm tra.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session013

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
