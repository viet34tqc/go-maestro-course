# Session 017 — Lời giải: Functional options và closures

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

NewClient tạo client với timeout 1s và tên default trước khi duyệt danh sách opts. Với mỗi phần tử, hàm kiểm tra option khác nil rồi mới gọi nó; nếu option trả lỗi, constructor dừng và trả nil cùng lỗi đó. Chỉ khi mọi option chạy thành công, client đã cấu hình đầy đủ mới được trả cho bên gọi.

WithTimeout và WithName trong mã đầy đủ tạo các closure kiểm tra giá trị nhận được rồi gán trường tương ứng. Vì NewClient gọi opts theo thứ tự đối số, hai option hợp lệ sửa cùng trường sẽ giữ giá trị của option cuối. Client bị sửa dở khi có lỗi vẫn chỉ là đối tượng nội bộ và không được trả ra ngoài.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{timeout: time.Second, name: "default"}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("nil option")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}
```

## Đáp án bài tập 2

Nếu hai option hợp lệ cùng sửa một trường, giá trị của option chạy cuối sẽ được giữ. Nếu option sau gặp lỗi, NewClient trả nil,error chứ không trả client đã được option trước sửa một phần. Tuy nhiên, tác động bên ngoài mà option đã tạo vẫn cần tự dọn, nên tránh đưa việc mở tài nguyên vào option.

Với cấu hình nhỏ chỉ có hai trường, Options struct thường đủ và dễ lần theo hơn. Functional options phù hợp hơn khi có nhiều lựa chọn tùy ý hoặc cần giữ cách gọi constructor ổn định trong thời gian dài. Dù dùng cách nào, quy tắc mặc định và kiểm tra lỗi vẫn phải được viết rõ.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session017

go 1.25.0
```

### `reference.go`

```go
package a06

import (
	"errors"
	"time"
)

type Client struct {
	timeout time.Duration
	name    string
}
type Option func(*Client) error

func (c *Client) Timeout() time.Duration { return c.timeout }
func (c *Client) Name() string           { return c.name }

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}
func WithName(name string) Option {
	return func(c *Client) error {
		if name == "" {
			return errors.New("name required")
		}
		c.name = name
		return nil
	}
}
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{timeout: time.Second, name: "default"}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("nil option")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a06

import (
	"fmt"
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	c, err := NewClient()
	if err != nil || c.Timeout() != time.Second || c.Name() != "default" {
		t.Fatal(c, err)
	}
	c, err = NewClient(WithName("edge"), WithTimeout(2*time.Second), WithTimeout(3*time.Second))
	if err != nil || c.Name() != "edge" || c.Timeout() != 3*time.Second {
		t.Fatal(c, err)
	}
	for _, o := range []Option{nil, WithTimeout(0), WithName("")} {
		if _, err := NewClient(o); err == nil {
			t.Fatal("invalid option")
		}
	}
}

func Example() {
	c, _ := NewClient(WithName("edge"), WithTimeout(2*time.Second))
	fmt.Println(c.Name(), c.Timeout())
	// Output:
	// edge 2s
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
