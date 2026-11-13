# Session 067 — Lời giải: Boundary và contract testing

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func DecodeContract(raw []byte) (Request, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func DecodeContract(raw []byte) (Request, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var req Request
	if err := dec.Decode(&req); err != nil {
		return Request{}, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Request{}, errors.New("trailing JSON")
	}
	if req.Tenant == "" || req.Limit < 1 || req.Limit > 100 {
		return Request{}, errors.New("invalid request")
	}
	return req, nil
}
```

DecodeContract dùng DisallowUnknownFields để field viết sai không bị bỏ qua âm thầm. Sau object đầu, nó thử đọc thêm và chỉ nhận io.EOF, nhờ đó hai JSON nối nhau không được coi như một request hợp lệ. Hàm chỉ trả Request khi tenant có giá trị và limit trong khoảng cho phép, nên input đọc được về cú pháp vẫn có thể bị từ chối về nội dung. Giá trị Request rỗng ở đường lỗi giúp caller không sử dụng dữ liệu mới đọc dở.


## Đáp án bài tập 2

**Tình huống:** Consumer mới thêm optional field nhưng server cũ reject unknown field. Ai sai? quy tắc API đã thống nhất tests nên bắt gì?

Chưa thể nói client hay server sai nếu chưa biết chính sách tương thích của API. Nếu server cam kết chấp nhận field mới chưa biết, decoder quá nghiêm đã làm hỏng cam kết đó. Nếu schema được quy định đóng và chỉ nhận field đã khai báo, client mới phải dùng phiên bản tương thích thay vì gửi thêm field tùy ý.

Test cần thể hiện chính sách đó bằng request có field lạ, null, giá trị ngoài khoảng và dữ liệu JSON thừa. Khi kiểm tra response, tập trung vào field và mã lỗi mà API hứa với client. Không buộc whitespace hoặc thứ tự key giống hệt nếu chúng không thuộc yêu cầu, vì điều đó có thể báo lỗi dù hai response mang cùng dữ liệu.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session067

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
	"io"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
)

type Request struct {
	Tenant string `json:"tenant"`
	Limit  int    `json:"limit"`
}

func DecodeContract(raw []byte) (Request, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var req Request
	if err := dec.Decode(&req); err != nil {
		return Request{}, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Request{}, errors.New("trailing JSON")
	}
	if req.Tenant == "" || req.Limit < 1 || req.Limit > 100 {
		return Request{}, errors.New("invalid request")
	}
	return req, nil
}

func main() { v, err := DecodeContract([]byte(`{"tenant":"t","limit":10}`)); fmt.Println(v, err) }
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
	"io"
)

var (
	_ = bytes.NewReader
	_ = json.Unmarshal
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
)

func TestContracts(t *testing.T) {
	v, err := DecodeContract([]byte(`{"tenant":"t","limit":1}`))
	if err != nil || v.Limit != 1 {
		t.Fatal(v, err)
	}
	for _, raw := range []string{`{"tenant":"t","limit":101}`, `{"tenant":"t","limit":0}`, `{"limit":1}`, `{"tenant":"t","limit":1,"typo":true}`, `{"tenant":"t","limit":1} {}`, `null`} {
		if _, err := DecodeContract([]byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
