# Session 018 — Lời giải: Struct embedding

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

NewRequest kiểm tra tenant không rỗng và path không rỗng trước khi đọc path[0]. Nếu path không bắt đầu bằng dấu /, hàm cũng trả Request rỗng cùng lỗi. Thứ tự kiểm tra độ dài trước giúp phép đọc ký tự đầu không gây panic với chuỗi rỗng.

Khi hợp lệ, hàm tạo Metadata có Tenant rồi đặt giá trị ấy vào trường nhúng của Request, đồng thời đặt Path. Literal phải lồng như vậy vì Tenant là trường trực tiếp của Metadata, không phải của Request. Các phương thức Label có sẵn tiếp tục dùng đúng receiver của chúng nên vẫn cho kết quả khác nhau.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func NewRequest(tenant, path string) (Request, error) {
	if tenant == "" || path == "" || path[0] != '/' {
		return Request{}, errors.New("tenant and absolute path required")
	}
	return Request{Metadata: Metadata{Tenant: tenant}, Path: path}, nil
}
```

## Đáp án bài tập 2

Một phương thức có receiver Metadata chỉ biết giá trị Metadata mà nó nhận. Nếu nó gọi Label của Metadata, lời gọi không tự chuyển sang Request.Label chỉ vì Metadata đang nằm trong Request. Cách nhúng của Go không tạo virtual dispatch như một số hệ thống lớp cha/con.

Request{Tenant:"x"} không biên dịch vì literal không nhận tên trường chỉ được truy cập qua promotion. Bạn cần tạo Metadata bên trong Request một cách rõ ràng. Khi có nhiều trường nhúng cùng đưa ra tên Tenant hoặc Label, đường dẫn đầy đủ cũng giúp chọn đúng trường hoặc phương thức mong muốn.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session018

go 1.25.0
```

### `reference.go`

```go
package a10

import "errors"

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func NewRequest(tenant, path string) (Request, error) {
	if tenant == "" || path == "" || path[0] != '/' {
		return Request{}, errors.New("tenant and absolute path required")
	}
	return Request{Metadata: Metadata{Tenant: tenant}, Path: path}, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a10

import (
	"fmt"
	"testing"
)

func TestEmbedding(t *testing.T) {
	r, err := NewRequest("acme", "/devices")
	if err != nil {
		t.Fatal(err)
	}
	if r.Tenant != "acme" || r.Label() != "request/acme/devices" || r.Metadata.Label() != "meta/acme" {
		t.Fatal(r)
	}
	for _, x := range [][2]string{{"", "/x"}, {"t", ""}, {"t", "relative"}} {
		if _, err := NewRequest(x[0], x[1]); err == nil {
			t.Fatal(x)
		}
	}
}

func Example() {
	r, _ := NewRequest("acme", "/devices")
	fmt.Println(r.Label(), r.Metadata.Label())
	// Output:
	// request/acme/devices meta/acme
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
