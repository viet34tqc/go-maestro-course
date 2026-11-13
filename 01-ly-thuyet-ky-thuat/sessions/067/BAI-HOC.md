# Session 067 — Boundary và contract testing

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết DecodeContract để kiểm tra cả cấu trúc JSON lẫn những giá trị endpoint cho phép. Sau bài này, bạn có thể giải thích chính sách field lạ ảnh hưởng client cũ và mới như thế nào, thay vì coi decoder nghiêm luôn là lựa chọn đúng.

## 2. Fundamental concepts

Một client có thể gửi JSON đọc được về cú pháp nhưng vẫn không hợp lệ với API. Chẳng hạn limit=1000 là số nguyên đúng kiểu, nhưng endpoint chỉ cho phép từ 1 đến 100 để tránh truy vấn quá lớn. Việc kiểm tra ở nơi nhận request giúp lỗi được trả trước khi core gọi provider hoặc database. Test quy tắc trao đổi dữ liệu cũng cần kiểm tra cách API xử lý input sai, không chỉ kiểm tra một request hợp lệ.

Lab chọn schema đóng, nghĩa là field ngoài danh sách đã biết sẽ bị từ chối. Khi client viết nhầm limti, decoder không âm thầm bỏ field rồi cho limit nhận zero. Sau khi decode object đầu tiên, hàm còn đọc tiếp để chắc không có JSON thứ hai phía sau. Đây là lựa chọn của bài; một API cam kết nhận field mới từ client tương lai có thể cần quy tắc bớt nghiêm hơn.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Contract test kiểm tra lời hứa ở boundary giữa hai bên. Fake có thể đúng với suy nghĩ của người viết nhưng sai với provider thật, nên cần biết mỗi test đang kiểm chứng boundary nào.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func main() {
	type request struct {
		Limit int `json:"limit"`
	}
	for _, raw := range []string{`{"limit":10}`, `{"limti":10}`} {
		dec := json.NewDecoder(bytes.NewBufferString(raw))
		dec.DisallowUnknownFields()
		var r request
		err := dec.Decode(&r)
		fmt.Println(err == nil && r.Limit >= 1 && r.Limit <= 100)
	}
}

// Output:
// true
// false
```

Chương trình nhận limit=10 và từ chối limti=10 nhờ DisallowUnknownFields kết hợp với kiểm tra giá trị. Hàm bài tập còn kiểm tra tenant, null và dữ liệu thừa sau object đầu. Tenant ở đây là dữ liệu dùng để luyện decode, không phải lý do để tin tenant client tự khai trong quyết định quyền. Muốn chứng minh mã lỗi và response mà người dùng thấy còn cần gọi qua HTTP hoặc gRPC thật, vì test decoder chưa đi qua các bước đó.

## 5. Why & Trade-offs

Kiểm tra dữ liệu ở đầu vào phù hợp khi client hoặc upstream có thể gửi JSON không đúng điều endpoint mong đợi. Quy tắc cần nêu cả kiểu, giá trị và cách xử lý field mới để client biết thay đổi nào còn tương thích. Test decoder giúp phát hiện sai dữ liệu sớm, còn kiểm tra mã lỗi công khai vẫn cần đi qua lớp HTTP hoặc gRPC dùng decoder đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/encoding/json#Decoder.DisallowUnknownFields).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodeContract(raw []byte) (Request, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. DecodeContract phải nhận request hợp lệ và từ chối field lạ, JSON thứ hai, tenant thiếu, null hoặc limit ngoài 1 đến 100. Những kiểm tra này cần xảy ra trước khi caller nhận được Request để xử lý tiếp.
2. **Giải thích:** Consumer mới thêm optional field nhưng server cũ reject unknown field. Ai sai? quy tắc API đã thống nhất tests nên bắt gì? Cho một ví dụ cụ thể và cách kiểm tra.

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
	panic("exercise not implemented")
}

func main() { v, err := DecodeContract([]byte(`{"tenant":"t","limit":10}`)); fmt.Println(v, err) }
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

Hàm cần viết: `func DecodeContract(raw []byte) (Request, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Consumer mới thêm optional field nhưng server cũ reject unknown field. Ai sai? quy tắc API đã thống nhất tests nên bắt gì?

Chưa thể nói client hay server sai nếu chưa biết chính sách tương thích của API. Nếu server cam kết chấp nhận field mới chưa biết, decoder quá nghiêm đã làm hỏng cam kết đó. Nếu schema được quy định đóng và chỉ nhận field đã khai báo, client mới phải dùng phiên bản tương thích thay vì gửi thêm field tùy ý.

Test cần thể hiện chính sách đó bằng request có field lạ, null, giá trị ngoài khoảng và dữ liệu JSON thừa. Khi kiểm tra response, tập trung vào field và mã lỗi mà API hứa với client. Không buộc whitespace hoặc thứ tự key giống hệt nếu chúng không thuộc yêu cầu, vì điều đó có thể báo lỗi dù hai response mang cùng dữ liệu.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session067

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
