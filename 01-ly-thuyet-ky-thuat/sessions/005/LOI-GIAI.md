# Session 005 — Lời giải: Zero value, nil và data presence

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Apply bắt đầu từ bản sao base rồi tách Tags của base nếu Tags khác nil. Việc dùng []string{} khi copy giữ được một slice rỗng khác nil; trường hợp base.Tags nil được để nguyên. Nếu patch.Enabled khác nil, hàm lấy đúng giá trị được trỏ tới, kể cả false, thay vì chỉ cập nhật khi giá trị là true.

Nếu patch.Tags không nil, hàm xét slice mà pointer ấy trỏ tới. Slice nil đặt out.Tags về nil, còn slice khác nil được copy sang mảng riêng bằng append. ValidateName ở mã đầy đủ trả con trỏ lỗi thật khi tên rỗng và return nil trực tiếp khi hợp lệ, tránh đưa một con trỏ lỗi nil vào interface.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Apply(base Settings, patch Patch) Settings {
	out := base
	if base.Tags != nil {
		out.Tags = append([]string{}, base.Tags...)
	}
	if patch.Enabled != nil {
		out.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		if *patch.Tags == nil {
			out.Tags = nil
		} else {
			out.Tags = append([]string{}, (*patch.Tags)...)
		}
	}
	return out
}
```

## Đáp án bài tập 2

Pointer bool giúp phân biệt không cung cấp trong API Go với cung cấp false, nhưng không tự phân biệt JSON thiếu trường và JSON null sau khi đọc vào struct mới. Muốn giữ cả ba trạng thái, bạn cần thêm cờ nhận biết trường đã xuất hiện và cờ biểu thị null, hoặc tự viết UnmarshalJSON. Option[T] có ích khi nó diễn đạt được những trạng thái mà kiểu gốc không chứa.

ValidateName phải trả nil interface thật trên đường thành công. Nếu return một biến *ValidationError đang nil, phép chuyển vào error vẫn giữ kiểu *ValidationError nên err != nil. Thêm nil check trong Error chỉ giúp lời gọi Error an toàn hơn, không sửa được lỗi nhận diện ấy.


## Đáp án bài tập 3 (đoán kết quả)

Kết quả là `0 0 true false false`. Slice tags nil và slice empty đều chưa có phần tử nên cùng có len bằng 0. Tuy nhiên, empty được tạo bằng literal slice rỗng khác nil, nên hai phép kiểm tra với nil cho hai kết quả khác nhau.

Biến err chứa kiểu *ValidationError cùng một con trỏ nil. Nó vẫn có kiểu cụ thể bên trong nên err == nil cho false. Kết quả này không phụ thuộc việc phương thức Error có tự xử lý receiver nil hay không.

## Đáp án bài tập 4 (tìm lỗi)

Khi name hợp lệ, biến e trong đoạn sai vẫn là con trỏ nil. Return e chuyển nó vào error interface cùng kiểu *ValidationError, nên bên gọi nhận err != nil dù tác giả muốn báo thành công. Việc Error có nhánh kiểm tra nil không thay đổi phép so interface này.

Hãy return nil trực tiếp trên đường hợp lệ và chỉ trả con trỏ lỗi có dữ liệu ở đường tên rỗng. Cách viết hai nhánh làm rõ có tạo lỗi hay không, thay vì để phép chuyển con trỏ nil vào interface làm mất ý nghĩa thành công.

Một cách sửa cụ thể là:

```go
func fixedName(name string) error {
    if name == "" { return &ValidationError{Message:"empty"} }
    return nil
}
```

Bạn có thể chạy các test trong phần tests của [bài học](../005/BAI-HOC.md) để đối chiếu kết quả.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session005

go 1.25.0
```

### `reference.go`

```go
// Package a20 demonstrates Zero value, nil, presence và typed nil.
package a20

type Settings struct {
	Enabled bool
	Tags    []string
}
type Patch struct {
	Enabled *bool
	Tags    *[]string
}
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	if e == nil {
		return "<nil validation error>"
	}
	return e.Message
}
func ValidateName(name string) error {
	if name == "" {
		return &ValidationError{Message: "empty name"}
	}
	return nil
}
func Apply(base Settings, patch Patch) Settings {
	out := base
	if base.Tags != nil {
		out.Tags = append([]string{}, base.Tags...)
	}
	if patch.Enabled != nil {
		out.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		if *patch.Tags == nil {
			out.Tags = nil
		} else {
			out.Tags = append([]string{}, (*patch.Tags)...)
		}
	}
	return out
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a20

import (
	"fmt"
	"testing"
)

func TestPresence(t *testing.T) {
	if err := ValidateName("ok"); err != nil {
		t.Fatal("typed nil error", err)
	}
	if err := ValidateName(""); err == nil {
		t.Fatal("missing validation")
	}
	base := Settings{Enabled: true, Tags: []string{"old"}}
	got := Apply(base, Patch{})
	got.Tags[0] = "new"
	if !got.Enabled || base.Tags[0] != "old" {
		t.Fatal("absent field or alias bug")
	}
	off := false
	empty := []string{}
	got = Apply(base, Patch{Enabled: &off, Tags: &empty})
	if got.Enabled || got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal(got)
	}
	var absent []string
	got = Apply(base, Patch{Tags: &absent})
	if got.Tags != nil {
		t.Fatal("nil not preserved")
	}
	tags := []string{"x"}
	got = Apply(base, Patch{Tags: &tags})
	got.Tags[0] = "y"
	if tags[0] != "x" {
		t.Fatal("patch slice shared")
	}
	if Apply(Settings{}, Patch{}).Tags != nil {
		t.Fatal("zero nil changed")
	}
}

func Example() {
	off := false
	s := Apply(Settings{Enabled: true}, Patch{Enabled: &off})
	fmt.Println(s.Enabled, s.Tags == nil)
	var e *ValidationError
	var err error = e
	fmt.Println(e == nil, err == nil)
	// Output:
	// false true
	// true false
}

func TestEmptyBasePreserved(t *testing.T) {
	got := Apply(Settings{Tags: []string{}}, Patch{})
	if got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal("non-nil empty became nil")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
