# Session 064 — Lời giải: Typed view, raw JSON và data fidelity

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func DecodeFlag(raw []byte) (OptionalBool, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func DecodeFlag(raw []byte) (OptionalBool, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return OptionalBool{}, err
	}
	if object == nil {
		return OptionalBool{}, errors.New("object required")
	}
	field, ok := object["enabled"]
	if !ok {
		return OptionalBool{}, nil
	}
	if bytes.Equal(bytes.TrimSpace(field), []byte("null")) {
		return OptionalBool{Present: true, Null: true}, nil
	}
	var value bool
	if err := json.Unmarshal(field, &value); err != nil {
		return OptionalBool{}, err
	}
	return OptionalBool{Present: true, Value: value}, nil
}
```

DecodeFlag đọc JSON thành map RawMessage trước để biết thuộc tính enabled có xuất hiện hay không. Nếu không có khóa, kết quả cho biết client không yêu cầu thay đổi; nếu có null, hàm giữ riêng trạng thái đó để API quyết định xóa hay từ chối. Những giá trị còn lại phải đọc được thành bool, nên string hoặc number không bị nhận như giá trị bật/tắt. Thứ tự này giữ ý định của client trước khi core áp dụng thay đổi lên cấu hình.


## Đáp án bài tập 2

**Tình huống:** PATCH {} và {"enabled":false} đều decode bool zero. Nếu handler luôn lưu false, bug gì xuất hiện? Null nên hiểu thế nào?

Giả sử tính năng đang bật và người dùng chỉ đổi tên thiết bị. PATCH không gửi enabled phải giữ trạng thái bật; nếu handler lưu bool zero thì lần đổi tên lại tắt tính năng ngoài ý muốn. Request gửi enabled=false thì khác: người dùng đã yêu cầu tắt, nên backend cần áp dụng false.

Null cần được API định nghĩa riêng: có thể là xóa cấu hình riêng, hoặc là dữ liệu không hợp lệ nếu trạng thái luôn phải bật hoặc tắt. Vì vậy OptionalBool giữ cả Present, Null và Value để bước xử lý không phải đoán lại ý client. Test {}, null, false và true riêng; omitempty chỉ tác động lúc tạo JSON, không khôi phục được thông tin đã mất trong lúc decode.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session064

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
)

type OptionalBool struct{ Present, Null, Value bool }

func DecodeFlag(raw []byte) (OptionalBool, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return OptionalBool{}, err
	}
	if object == nil {
		return OptionalBool{}, errors.New("object required")
	}
	field, ok := object["enabled"]
	if !ok {
		return OptionalBool{}, nil
	}
	if bytes.Equal(bytes.TrimSpace(field), []byte("null")) {
		return OptionalBool{Present: true, Null: true}, nil
	}
	var value bool
	if err := json.Unmarshal(field, &value); err != nil {
		return OptionalBool{}, err
	}
	return OptionalBool{Present: true, Value: value}, nil
}

func main() {
	v, err := DecodeFlag([]byte(`{"enabled":false}`))
	fmt.Println(v.Present, v.Null, v.Value, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	cases := []struct {
		raw  string
		want OptionalBool
	}{{`{}`, OptionalBool{}}, {`{"enabled":null}`, OptionalBool{Present: true, Null: true}}, {`{"enabled":false}`, OptionalBool{Present: true}}, {`{"enabled":true}`, OptionalBool{Present: true, Value: true}}}
	for _, c := range cases {
		got, err := DecodeFlag([]byte(c.raw))
		if err != nil || got != c.want {
			t.Fatalf("%s: %+v %v", c.raw, got, err)
		}
	}
	for _, raw := range []string{`null`, `[]`, `{"enabled":"false"}`, `{"enabled":0}`, `{`} {
		if _, err := DecodeFlag([]byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
