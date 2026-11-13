# Session 018 — Struct embedding

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo struct có Metadata nhúng và gọi đúng phương thức của từng kiểu.

## 2. Fundamental concepts

Nhúng struct, gọi là embedding, nghĩa là đưa một kiểu vào struct khác dưới dạng trường không ghi tên riêng. Request trong ví dụ nhúng Metadata, nên r.Tenant là cách viết ngắn của r.Metadata.Tenant. Go gọi việc đưa trường hoặc phương thức ra cách truy cập ngắn như vậy là promotion; dữ liệu Metadata vẫn nằm trong trường nhúng của Request.

Nếu Request tự có Label, lời gọi r.Label sẽ chọn phương thức của Request. Phương thức Metadata.Label vẫn tồn tại và gọi được qua r.Metadata.Label. Metadata không tự biết nó được đặt trong Request, nên cách nhúng này không tạo cơ chế phương thức lớp cha tự chuyển sang phương thức lớp con.

Chương trình sau tạo Request bằng literal lồng nhau để điền Tenant vào Metadata, rồi điền Path của Request. Sau đó, nó gọi cả hai phiên bản Label để bạn thấy chúng làm việc với hai receiver khác nhau. Đây là chương trình hoàn chỉnh có thể chạy riêng.

## 3. Mental model

Embedding giúp một type đưa methods của field được embed ra cách gọi thuận tiện hơn. Nó không biến hai types thành quan hệ kế thừa, và methods được promote vẫn thực hiện trên receiver vốn có của chúng.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func main() {
	r := Request{Metadata: Metadata{Tenant: "a"}, Path: "/devices"}
	fmt.Println(r.Tenant)
	fmt.Println(r.Label(), r.Metadata.Label())
}

// Output:
// a
// request/a/devices meta/a
```

r.Tenant đọc được giá trị a nhờ đường truy cập được rút ngắn từ r.Metadata.Tenant. Nhưng hai lời gọi Label cho hai chuỗi khác nhau: Request dùng cả tenant và path, còn Metadata chỉ dùng tenant. Phương thức ngoài không xóa hay thay nội dung của phương thức thuộc Metadata.

Đoạn bổ sung ghi đầy đủ đường đi r.Metadata.Tenant thay vì dùng cách gọi ngắn. Khi tạo literal, bạn cũng phải viết Metadata: Metadata{...} vì Tenant không được khai báo trực tiếp trong Request. Bạn đặt đoạn này trong main với các kiểu đã có.

```go
r := Request{Metadata: Metadata{Tenant: "b"}}
fmt.Println(r.Metadata.Tenant) // b
```

## 5. Why & Trade-offs

Embedding phù hợp khi một kiểu thật sự muốn công bố các trường hoặc phương thức của kiểu chứa bên trong. Nếu chỉ muốn giữ một thành phần để tự ủy quyền vài lời gọi, trường có tên thường giúp API dễ kiểm soát hơn. Khi hai trường nhúng đưa ra cùng tên ở cùng mức, bạn cần viết đường dẫn đầy đủ thay vì dựa vào cách truy cập ngắn bị mơ hồ.

Literal chỉ được ghi tên các trường khai báo trực tiếp trong struct đang tạo. Vì vậy Request{Tenant:"x"} không hợp lệ dù r.Tenant là phép đọc hợp lệ sau khi đã có r. Hãy phân biệt cú pháp tạo giá trị với cú pháp truy cập giá trị đã tạo.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Struct_types](https://go.dev/ref/spec#Struct_types); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết NewRequest và tạo kết quả bằng literal có ghi rõ tên trường, trong đó Metadata được tạo lồng bên trong Request. Tenant không được rỗng và path phải bắt đầu bằng dấu /; đầu vào không đạt cần được trả bằng lỗi. Hãy giữ Metadata là trường nhúng như khai báo có sẵn. Request.Label và Metadata.Label vẫn phải có kết quả riêng theo đúng hai phương thức đã khai báo, không thay chúng thành một cách gọi duy nhất.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu phương thức Metadata gọi Label, nó có tự chuyển sang Request.Label không? Vì sao Request{Tenant:"x"} không biên dịch?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a10 contains an intentionally unfinished student exercise.
package a10

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func NewRequest(tenant, path string) (Request, error) {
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

### Đáp án bài tập 2

Một phương thức có receiver Metadata chỉ biết giá trị Metadata mà nó nhận. Nếu nó gọi Label của Metadata, lời gọi không tự chuyển sang Request.Label chỉ vì Metadata đang nằm trong Request. Cách nhúng của Go không tạo virtual dispatch như một số hệ thống lớp cha/con.

Request{Tenant:"x"} không biên dịch vì literal không nhận tên trường chỉ được truy cập qua promotion. Bạn cần tạo Metadata bên trong Request một cách rõ ràng. Khi có nhiều trường nhúng cùng đưa ra tên Tenant hoặc Label, đường dẫn đầy đủ cũng giúp chọn đúng trường hoặc phương thức mong muốn.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session018

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
