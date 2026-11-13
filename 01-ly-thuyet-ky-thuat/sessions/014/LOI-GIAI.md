# Session 014 — Lời giải: Useful zero value

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Add kiểm tra s.values có nil hay không trước khi gán phần tử. Nếu nil, nó dùng make để tạo map rồi gán key v với giá trị struct{}{}, là giá trị rỗng chỉ dùng để đánh dấu key hiện diện. Nếu key đã có, phép gán chỉ đặt lại cùng dấu hiệu nên số phần tử không tăng.

Has dùng phép tra map có thêm kết quả bool để nhận biết key tồn tại. Len trả len của map, vốn hoạt động cả khi map nil. Vì chuỗi rỗng vẫn là key string hợp lệ, lời giải không loại riêng v == "".

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}
```

## Đáp án bài tập 2

var s Set có một struct và các trường được điền zero value, nên Add có chỗ để lưu map mới. var p *Set thì không có struct được trỏ tới; khả năng dùng zero value của Set không tự áp dụng cho con trỏ nil ấy. Nếu cần hỗ trợ nil receiver, phương thức phải công bố và xử lý riêng.

Copy Set sau Add chỉ copy thông tin trỏ đến map, nên hai Set vẫn chia sẻ dữ liệu. Chúng cũng không tự an toàn khi nhiều goroutine ghi cùng lúc. Bạn cần một bản copy map thật sự để tách dữ liệu, hoặc thêm đồng bộ nếu chủ động cho nhiều bên dùng chung.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session014

go 1.25.0
```

### `reference.go`

```go
package a07

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}
func (s *Set) Has(v string) bool { _, ok := s.values[v]; return ok }
func (s *Set) Len() int          { return len(s.values) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a07

import (
	"fmt"
	"testing"
)

func TestZeroSet(t *testing.T) {
	var s Set
	if s.Has("x") || s.Len() != 0 {
		t.Fatal("zero must be empty")
	}
	s.Add("x")
	s.Add("x")
	s.Add("")
	if !s.Has("x") || !s.Has("") || s.Len() != 2 {
		t.Fatal("set semantics")
	}
}

func Example() {
	var s Set
	s.Add("edge")
	s.Add("edge")
	fmt.Println(s.Has("edge"), s.Len())
	// Output:
	// true 1
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
