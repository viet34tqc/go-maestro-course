# Session 017 — Functional options và closures

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo client bằng các option chạy theo thứ tự. Bạn cũng sẽ biết cách trả lỗi khi option sai.

## 2. Fundamental concepts

Functional option là một tùy chọn được biểu diễn bằng hàm. Thay vì đưa một struct cấu hình cho NewClient, bạn có thể truyền các hàm như WithName("edge"); mỗi hàm yêu cầu một thay đổi có tên rõ ràng. NewClient tạo cấu hình mặc định trước, rồi lần lượt áp dụng những yêu cầu đó.

WithName không nhất thiết sửa client ngay tại lúc bạn gọi nó. Nó trả một hàm nhỏ nhớ giá trị name đã nhận; kiểu hàm giữ biến ở phạm vi bên ngoài như vậy gọi là closure. Trong lab, Option còn trả error để giá trị sai được báo trong quá trình tạo client, thay vì để client được dùng rồi mới thất bại.

Ví dụ sau lược bỏ kiểm tra lỗi để bạn tập trung vào thứ tự áp dụng option. Client bắt đầu với tên default, sau đó nhận hai hàm đổi tên lần lượt thành a và b. Bạn có thể lưu toàn bộ chương trình thành main.go để quan sát tên cuối cùng.

## 3. Mental model

Mỗi functional option là một thao tác nhỏ sửa cấu hình trước khi tạo đối tượng. Hãy theo dõi thứ tự áp dụng options và thời điểm validation; hai options cùng sửa một field có thể tạo kết quả phụ thuộc thứ tự.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Client struct{ Name string }
type Option func(*Client)

func WithName(s string) Option { return func(c *Client) { c.Name = s } }

func main() {
	c := &Client{Name: "default"}
	for _, option := range []Option{WithName("a"), WithName("b")} {
		option(c)
	}
	fmt.Println(c.Name)
}

// Output:
// b
```

Kết quả là b vì option thứ hai chạy sau và gán lại cùng trường Name. Không có quy tắc tự phát hiện hai option đang xung đột; kết quả phụ thuộc thứ tự mà constructor áp dụng chúng. Lab giữ quy tắc chạy sau thắng này và bổ sung lỗi khi giá trị không hợp lệ.

Một biến có kiểu hàm cũng có thể nil khi chưa được gán hàm nào. Đoạn bổ sung kiểm tra tình huống đó; nếu gọi option ngay thay vì kiểm tra, chương trình sẽ panic. Bạn đặt đoạn này trong main với kiểu Option và import fmt đã có.

```go
var option Option
fmt.Println(option == nil) // true; không được gọi hàm nil
```

## 5. Why & Trade-offs

Cách cấu hình bằng hàm hữu ích khi API có nhiều lựa chọn và muốn thêm lựa chọn mới mà không đổi chữ ký NewClient. Với chỉ hai trường đơn giản, một struct cấu hình có thể dễ đọc hơn vì người dùng thấy tất cả lựa chọn tại một chỗ. Hãy chọn cách giúp người gọi hiểu yêu cầu, không chỉ chọn vì tên pattern quen thuộc.

Option nên tập trung sửa cấu hình trong bộ nhớ. Nếu một option mở socket rồi option sau trả lỗi, việc NewClient trả nil không tự đóng socket đã mở. Một cách dễ quản lý hơn là áp dụng và kiểm tra toàn bộ cấu hình trước, rồi mới tạo các tài nguyên cần đóng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Function_types](https://go.dev/ref/spec#Function_types); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành WithTimeout, WithName và NewClient. Khi không có option thay đổi, client cần có timeout 1s và tên "default". WithTimeout phải trả lỗi nếu thời gian không dương, còn WithName phải trả lỗi nếu tên rỗng. NewClient cần kiểm tra từng option trước khi gọi và trả lỗi nếu gặp option nil.

   Các option được áp dụng theo đúng thứ tự bên gọi truyền vào. Nếu nhiều option hợp lệ cùng đổi một trường, giá trị được đặt sau cùng sẽ được giữ. Nếu có option trả lỗi, constructor phải trả nil cùng lỗi ấy, không trả một client mới chỉ được cấu hình một phần.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu hai option sửa cùng trường thì kết quả nào được giữ? Nếu option sau bị lỗi thì hàm trả client nào? Với chỉ hai trường cấu hình, có cần dùng tùy chọn bằng hàm không?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a06 contains an intentionally unfinished student exercise.
package a06

import (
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
	panic("exercise not implemented")
}
func WithName(name string) Option {
	panic("exercise not implemented")
}
func NewClient(opts ...Option) (*Client, error) {
	panic("exercise not implemented")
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

### Đáp án bài tập 2

Nếu hai option hợp lệ cùng sửa một trường, giá trị của option chạy cuối sẽ được giữ. Nếu option sau gặp lỗi, NewClient trả nil,error chứ không trả client đã được option trước sửa một phần. Tuy nhiên, tác động bên ngoài mà option đã tạo vẫn cần tự dọn, nên tránh đưa việc mở tài nguyên vào option.

Với cấu hình nhỏ chỉ có hai trường, Options struct thường đủ và dễ lần theo hơn. Functional options phù hợp hơn khi có nhiều lựa chọn tùy ý hoặc cần giữ cách gọi constructor ổn định trong thời gian dài. Dù dùng cách nào, quy tắc mặc định và kiểm tra lỗi vẫn phải được viết rõ.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session017

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
