# Session 015 — Constructor validation

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách kiểm tra URL trước khi tạo Endpoint. Bạn cũng sẽ biết cách hiểu giới hạn của kiểm tra cú pháp.

## 2. Fundamental concepts

Hàm khởi tạo có thể nhận dữ liệu thô, kiểm tra nó rồi mới trả một giá trị phù hợp để dùng tiếp. Endpoint trong bài giữ chuỗi URL trong trường raw không xuất ra ngoài package, nên package khác không thể trực tiếp gán lại trường đó sau khi đã kiểm tra. Tuy vậy, bạn vẫn có thể tạo giá trị Endpoint rỗng bằng var, nên cần dùng kết quả constructor đúng cách.

Phân tích được URL chưa có nghĩa URL đáp ứng yêu cầu của ứng dụng. Chẳng hạn, /devices là một đường dẫn hợp lệ nhưng chưa có scheme và hostname để gửi HTTP tới máy chủ. Bài yêu cầu URL tuyệt đối dùng http hoặc https, có hostname và không có phần tên đăng nhập/mật khẩu trong URL.

Ví dụ sau dùng url.Parse rồi kiểm tra các phần của hai chuỗi URL. Địa chỉ đầu chỉ rõ giao thức và máy chủ, còn địa chỉ sau chỉ có đường dẫn. Bạn chạy chương trình để thấy vì sao chỉ kiểm tra lỗi của Parse chưa đủ quyết định có chấp nhận địa chỉ hay không.

## 3. Mental model

Constructor là một điểm kiểm soát trước khi state được đưa vào dùng. Kiểm tra điều kiện tại đây giúp phần xử lý phía sau bớt phải đoán đối tượng đã được chuẩn bị đúng hay chưa.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	for _, raw := range []string{"https://example.com/devices", "/devices"} {
		u, err := url.Parse(raw)
		valid := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
		fmt.Println(valid)
	}
}

// Output:
// true
// false
```

Dòng đầu là true vì URL dùng https và có hostname. Dòng sau là false vì /devices không đáp ứng điều kiện URL tuyệt đối mà bài cần. Cả hai trường hợp cho thấy kiểm tra cú pháp của thư viện và kiểm tra yêu cầu ứng dụng là hai bước liên quan nhưng không giống nhau.

Đoạn bổ sung phân tích URL có user:pass trước hostname. u.User khác nil cho biết URL chứa thông tin đăng nhập; NewEndpoint phải từ chối trường hợp ấy theo yêu cầu bài. Bạn dùng đoạn này trong main và giữ import net/url cùng fmt.

```go
u, _ := url.Parse("https://user:pass@example.com")
fmt.Println(u.User != nil) // true: bài tập phải từ chối
```

## 5. Why & Trade-offs

Kiểm tra URL trong constructor giúp lỗi cấu hình được phát hiện sớm mà không cần gửi request thật. Nó không chứng minh máy chủ đang hoạt động và cũng không tự ngăn SSRF, tức việc ứng dụng bị lợi dụng để gọi tới địa chỉ nội bộ hoặc địa chỉ không được phép. Nếu nhận URL từ nguồn không đáng tin, cần thêm quy tắc host/IP, DNS và redirect ở nơi thực sự gửi request.

Không nên coi việc ping máy chủ trong constructor là thay thế cho kiểm tra cú pháp. Khả năng truy cập có thể đổi ngay sau lần ping, và việc chờ mạng sẽ làm khởi tạo cùng test khó kiểm soát hơn. Khi cần kiểm tra sức khỏe dịch vụ, hãy thực hiện như một thao tác riêng có context và timeout.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Exported_identifiers](https://go.dev/ref/spec#Exported_identifiers); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết NewEndpoint để nhận URL tuyệt đối dùng http hoặc https và có hostname. Nếu URL có thông tin tên đăng nhập/mật khẩu, constructor phải từ chối dù các phần khác có vẻ hợp lệ. Khi dữ liệu không hợp lệ, hàm cần trả Endpoint rỗng cùng lỗi; khi hợp lệ, nó giữ URL để String có thể đọc lại. Hãy giữ raw là trường riêng để package ngoài không sửa chuỗi đã kiểm tra trực tiếp.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Kiểm tra URL trong bài có ngăn SSRF hoặc chứng minh máy chủ truy cập được không? Có nên gửi request kiểm tra mạng ngay trong hàm khởi tạo?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a08 contains an intentionally unfinished student exercise.
package a08

type Endpoint struct{ raw string }

func (e Endpoint) String() string { return e.raw }

func NewEndpoint(raw string) (Endpoint, error) {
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

### Đáp án bài tập 2

Một URL đúng cú pháp vẫn có thể trỏ đến máy chủ nội bộ, địa chỉ không được cho phép hoặc máy đang tắt. Vì vậy constructor của bài không chứng minh chống SSRF hay kết nối thành công. Các quy tắc truy cập và giới hạn thời gian cần được kiểm tra ở thao tác mạng thực tế.

Nếu ping ngay trong constructor, việc tạo Endpoint phụ thuộc tình trạng mạng và có thể trở nên chậm hoặc không ổn định trong test. Tách kiểm tra cấu hình khỏi kiểm tra sức khỏe giúp mỗi thao tác có yêu cầu rõ hơn. Khi cần probe, hãy truyền context và timeout để bên gọi kiểm soát việc chờ.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session015

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
