# Session 003 — Lời giải: Functions, closures, variadic và method values

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

MapLabels kiểm tra callback khác nil ngay từ đầu, kể cả khi không có input, vì thiếu callback là lỗi cấu hình của lời gọi. Sau đó nó tạo out bằng make để trường hợp không có chuỗi vẫn trả slice rỗng khác nil. Mỗi input được chuyển cho callback theo thứ tự, và kết quả hợp lệ được thêm vào out.

Khi callback trả lỗi, hàm dừng ngay và trả nil slice cùng lỗi bọc %w có chỉ số của input. Nó không trả danh sách làm dở khiến người gọi tưởng công việc đã hoàn tất. NewSequence trong mã đầy đủ giữ biến đếm riêng cho mỗi lần tạo, còn Label dùng value receiver để method value lưu được bản sao đúng như ví dụ.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	if normalize == nil {
		return nil, fmt.Errorf("nil normalizer")
	}
	out := make([]string, 0, len(inputs))
	for i, s := range inputs {
		v, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
		out = append(out, v)
	}
	return out, nil
}
```

## Đáp án bài tập 2

Truyền một hàm giúp diễn đạt gọn một thao tác độc lập và cho test thay bằng hàm giả dễ dàng. Nếu nhiều phương thức cùng mô tả một thành phần, interface có thể giữ yêu cầu chung rõ hơn một nhóm callback rời rạc. Không cần tạo interface chỉ vì muốn truyền một hàm lấy giờ.

Sequence đọc rồi tăng cùng một biến qua mỗi lần gọi, nên gọi đồng thời mà không bảo vệ sẽ gây race. Muốn dùng chung giữa goroutine cần khóa hoặc cơ chế atomic cùng quy tắc tràn số phù hợp. Tham số ...string chỉ giúp cách gọi thuận tiện; bên trong MapLabels nó vẫn được xử lý như slice theo thứ tự.


## Đáp án bài tập 3 (đoán kết quả)

Chương trình in `a:x 0 1`. Khi f := l.Label được tạo, Label dùng value receiver nên f giữ bản sao l có Prefix bằng a:. Việc đổi l.Prefix về sau chỉ sửa l hiện tại, không thay bản receiver mà f đã giữ.

Sequence giữ biến đếm trong closure qua các lần gọi. Lần đầu nó lấy 0 rồi tăng biến bên trong; lần sau nó lấy 1 rồi lại tăng. Do đó hai lời gọi liên tiếp trong Println không khởi động lại bộ đếm từ 0.

## Đáp án bài tập 4 (tìm lỗi)

Với inputs gồm "a" và "b", các callback trong đoạn sai đều trả "b". Vòng lặp đang gán bằng = vào biến current đã khai báo bên ngoài, nên mọi closure giữ cùng một biến và đọc giá trị cuối cùng của nó lúc được gọi. Không có bản sao riêng cho từng callback trong cách viết ấy.

Trên Go 1.25, dùng for _, current := range inputs tạo biến của từng lượt và giúp mỗi closure nhớ giá trị của lượt đó. Bạn cũng có thể tạo một biến cục bộ mới trong lượt trước khi tạo closure. Quy tắc tạo biến mỗi lượt không áp dụng cho cách gán = vào biến đã tồn tại.

Một cách sửa cụ thể là:

```go
func fixed(inputs []string) []func() string {
    fs := make([]func() string, 0, len(inputs))
    for _, current := range inputs {
        fs = append(fs, func() string { return current })
    }
    return fs
}
// fixed([]string{"a", "b"})[0]() == "a" on Go 1.25.
```

Bạn có thể chạy các test trong phần tests của [bài học](../003/BAI-HOC.md) để đối chiếu kết quả.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session003

go 1.25.0
```

### `reference.go`

```go
// Package a19 demonstrates Functions, closures, method values và callback injection.
package a19

import (
	"fmt"
)

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string { return l.Prefix + s }
func NewSequence(start int) func() int  { return func() int { n := start; start++; return n } }
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	if normalize == nil {
		return nil, fmt.Errorf("nil normalizer")
	}
	out := make([]string, 0, len(inputs))
	for i, s := range inputs {
		v, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
		out = append(out, v)
	}
	return out, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a19

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCallbacks(t *testing.T) {
	seq := NewSequence(4)
	other := NewSequence(4)
	if seq() != 4 || seq() != 5 || other() != 4 {
		t.Fatal("closure state leaked")
	}
	l := Labeler{Prefix: "a:"}
	bound := l.Label
	l.Prefix = "b:"
	if bound("x") != "a:x" {
		t.Fatal("value receiver was not captured")
	}
	sentinel := errors.New("stop")
	calls := 0
	got, err := MapLabels(func(s string) (string, error) {
		calls++
		if s == "bad" {
			return "", sentinel
		}
		return strings.ToUpper(s), nil
	}, "ok", "bad", "later")
	if got != nil || !errors.Is(err, sentinel) || calls != 2 {
		t.Fatal(got, err, calls)
	}
	got, err = MapLabels(func(s string) (string, error) { return s + "!", nil }, "a", "b")
	if err != nil || !reflect.DeepEqual(got, []string{"a!", "b!"}) {
		t.Fatal(got, err)
	}
	got, err = MapLabels(func(s string) (string, error) { return s, nil })
	if err != nil || got == nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := MapLabels(nil); err == nil {
		t.Fatal("nil callback accepted")
	}
}

func Example() {
	next := NewSequence(10)
	fmt.Println(next(), next())
	l := Labeler{Prefix: "dev:"}
	f := l.Label
	l.Prefix = "new:"
	fmt.Println(f("42"))
	// Output:
	// 10 11
	// dev:42
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
