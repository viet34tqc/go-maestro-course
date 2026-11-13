# Session 064 — Typed view, raw JSON và data fidelity

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài này, bạn có thể giải thích vì sao một request không gửi `enabled` phải được xử lý khác request gửi `enabled=false`. Bạn sẽ viết `DecodeFlag` để giữ được các trường hợp thiếu, null, false và true, rồi dùng kết quả đó để quyết định cập nhật cấu hình mà không làm mất ý định của client.

## 2. Fundamental concepts

Giả sử một thiết bị đang có cấu hình `enabled=true`, nghĩa là tính năng đang bật. Người dùng chỉ sửa tên thiết bị, nên ứng dụng gửi PATCH với tên mới và không gửi thuộc tính `enabled`. Backend phải giữ nguyên trạng thái bật, vì người dùng chưa yêu cầu thay đổi nó. Nếu backend đọc request vào một struct chỉ có `Enabled bool`, giá trị mặc định `false` của Go có thể khiến lần đổi tên này vô tình tắt tính năng.

Vấn đề ở đây là phải giữ được cả giá trị lẫn thông tin client có gửi thuộc tính hay không. Trong JSON, `{}` không có thuộc tính `enabled`, còn `{"enabled":false}` có gửi thuộc tính và yêu cầu đặt nó bằng false. Đây là khác biệt về presence, tức sự có mặt của thuộc tính trong request. Khi handler biết thuộc tính có mặt hay không, nó mới quyết định đúng giữa giữ nguyên cấu hình và cập nhật cấu hình.

Giá trị `null` tạo thêm một trường hợp cần được quy định rõ trong API. Chẳng hạn, API có thể cho phép `{"enabled":null}` xóa cấu hình riêng để thiết bị dùng giá trị mặc định của hệ thống; một API khác có thể từ chối null vì thiết bị luôn phải có trạng thái bật hoặc tắt. Pointer `*bool` thường phân biệt được false với nil, nhưng khi decode JSON thông thường, cả thuộc tính thiếu lẫn null đều có thể thành nil. Vì vậy, bài này dùng `json.RawMessage` để giữ phần JSON của từng thuộc tính trước khi quyết định đọc nó thành bool.

Chương trình dưới đọc ba request mà không áp dụng thay đổi lên thiết bị. Nó tìm khóa `enabled` trong map trước, rồi mới xem phần JSON còn giữ lại là null hay false. Đây là bước giúp handler tránh mất ý định của người dùng ngay lúc đọc request.

Chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Typed view chỉ giữ những gì type biểu diễn được; raw JSON có thể còn fields mà code chưa biết. Khi chuyển đổi dữ liệu, hãy hỏi field nào cần hiểu và field nào cần giữ nguyên để không mất ý nghĩa.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	for _, raw := range []string{`{}`, `{"enabled":null}`, `{"enabled":false}`} {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &fields); err != nil {
			panic(err)
		}
		value, present := fields["enabled"]
		if !present {
			fmt.Println("missing")
			continue
		}
		fmt.Println("present", string(value))
	}
}

// Output:
// missing
// present null
// present false
```

Dòng `missing` cho biết request đầu tiên không đề cập tới `enabled`, nên handler có thể giữ cấu hình đang có. Hai dòng bắt đầu bằng `present` cho biết client đã gửi thuộc tính; phần phía sau vẫn giữ nguyên null hoặc false để bước xử lý tiếp theo phân biệt chúng. Chương trình chưa quyết định null có hợp lệ hay không, vì đó là quy tắc riêng của API chứ không phải quy tắc chung của JSON.

Bài học này còn áp dụng khi dữ liệu có số lớn hoặc những thuộc tính chưa được biết tới. Ví dụ, đọc một ID nguyên lớn vào `float64` có thể làm mất độ chính xác, còn đọc vào struct rồi marshal lại có thể bỏ thuộc tính lạ. Vì vậy, chỉ chuyển raw JSON sang kiểu cụ thể khi đã biết cần giữ những thông tin nào; việc đổi kiểu cho tiện dùng không được âm thầm thay nội dung mà client gửi.

## 5. Why & Trade-offs

Việc giữ raw JSON hoặc kiểu có presence hữu ích khi PATCH phải phân biệt không thay đổi với thay đổi thành zero, false hoặc null. Nếu decode quá sớm vào kiểu làm gộp những trường hợp này, core không còn đủ thông tin để sửa đúng ý người dùng. Người thiết kế nên chọn cách biểu diễn từ quy tắc cập nhật của API, thay vì chọn bool cho ngắn rồi tìm cách đoán lại sau đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/encoding/json#RawMessage).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodeFlag(raw []byte) (OptionalBool, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Kết quả DecodeFlag phải giữ khác biệt giữa thuộc tính thiếu, null, false và true để bước cập nhật không phải đoán ý client. Hàm phải trả lỗi khi JSON không phải object, khi enabled là string hoặc number, hoặc khi JSON sai cú pháp.
2. **Giải thích:** PATCH {} và {"enabled":false} đều decode bool zero. Nếu handler luôn lưu false, bug gì xuất hiện? Null nên hiểu thế nào? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	v, err := DecodeFlag([]byte(`{"enabled":false}`))
	fmt.Println(v.Present, v.Null, v.Value, err)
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

Hàm cần viết: `func DecodeFlag(raw []byte) (OptionalBool, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** PATCH {} và {"enabled":false} đều decode bool zero. Nếu handler luôn lưu false, bug gì xuất hiện? Null nên hiểu thế nào?

Giả sử tính năng đang bật và người dùng chỉ đổi tên thiết bị. PATCH không gửi enabled phải giữ trạng thái bật; nếu handler lưu bool zero thì lần đổi tên lại tắt tính năng ngoài ý muốn. Request gửi enabled=false thì khác: người dùng đã yêu cầu tắt, nên backend cần áp dụng false.

Null cần được API định nghĩa riêng: có thể là xóa cấu hình riêng, hoặc là dữ liệu không hợp lệ nếu trạng thái luôn phải bật hoặc tắt. Vì vậy OptionalBool giữ cả Present, Null và Value để bước xử lý không phải đoán lại ý client. Test {}, null, false và true riêng; omitempty chỉ tác động lúc tạo JSON, không khôi phục được thông tin đã mất trong lúc decode.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session064

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
