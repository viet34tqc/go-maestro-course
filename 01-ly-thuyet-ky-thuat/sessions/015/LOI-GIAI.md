# Session 015 — Lời giải: Constructor validation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

NewEndpoint gọi url.Parse để có thể đọc scheme, hostname và thông tin đăng nhập riêng biệt. Nó trả Endpoint rỗng cùng lỗi nếu parse thất bại, scheme không phải http/https, hostname rỗng hoặc có u.User. Cách kiểm tra này chỉ chấp nhận những phần mà yêu cầu bài đã công bố.

Khi mọi điều kiện đều đạt, hàm lấy u.String để lưu vào trường raw và trả Endpoint cùng nil error. Trường riêng giúp package ngoài không sửa raw trực tiếp; nó không cấm giá trị mặc định rỗng tồn tại, nên bên gọi vẫn chỉ nên dùng kết quả constructor sau khi kiểm tra không có lỗi.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func NewEndpoint(raw string) (Endpoint, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return Endpoint{}, errors.New("absolute HTTP endpoint without credentials required")
	}
	return Endpoint{raw: u.String()}, nil
}
```

## Đáp án bài tập 2

Một URL đúng cú pháp vẫn có thể trỏ đến máy chủ nội bộ, địa chỉ không được cho phép hoặc máy đang tắt. Vì vậy constructor của bài không chứng minh chống SSRF hay kết nối thành công. Các quy tắc truy cập và giới hạn thời gian cần được kiểm tra ở thao tác mạng thực tế.

Nếu ping ngay trong constructor, việc tạo Endpoint phụ thuộc tình trạng mạng và có thể trở nên chậm hoặc không ổn định trong test. Tách kiểm tra cấu hình khỏi kiểm tra sức khỏe giúp mỗi thao tác có yêu cầu rõ hơn. Khi cần probe, hãy truyền context và timeout để bên gọi kiểm soát việc chờ.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session015

go 1.25.0
```

### `reference.go`

```go
package a08

import (
	"errors"
	"net/url"
)

type Endpoint struct{ raw string }

func (e Endpoint) String() string { return e.raw }

func NewEndpoint(raw string) (Endpoint, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return Endpoint{}, errors.New("absolute HTTP endpoint without credentials required")
	}
	return Endpoint{raw: u.String()}, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a08

import (
	"fmt"
	"testing"
)

func TestEndpoint(t *testing.T) {
	for _, s := range []string{"https://example.com/api", "http://localhost:8080"} {
		e, err := NewEndpoint(s)
		if err != nil || e.String() != s {
			t.Fatal(e, err)
		}
	}
	for _, s := range []string{"", "/relative", "ftp://example.com", "https://user:pass@example.com", "https://"} {
		if _, err := NewEndpoint(s); err == nil {
			t.Fatal("invalid endpoint", s)
		}
	}
}

func Example() {
	e, _ := NewEndpoint("https://example.com/api")
	fmt.Println(e.String())
	// Output:
	// https://example.com/api
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
