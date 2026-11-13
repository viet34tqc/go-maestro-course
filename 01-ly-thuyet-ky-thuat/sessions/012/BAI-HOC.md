# Session 012 — Interfaces, method sets và assertions

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách kiểm tra interface an toàn. Bạn cũng sẽ biết cách phân biệt interface nil với interface chứa con trỏ nil.

## 2. Fundamental concepts

Interface mô tả những phương thức mà một giá trị cần có để được dùng ở một vị trí. Chẳng hạn, hàm chỉ cần đọc tên có thể nhận Namer, thay vì phụ thuộc toàn bộ Device. Go tự kiểm tra các phương thức của kiểu, nên bạn không cần khai báo một câu lệnh implements riêng.

Mỗi kiểu có một tập phương thức, gọi là method set. Trong bài này, Name được khai báo với receiver *Device, vì vậy *Device đáp ứng Namer còn Device thì không. Việc Go tự lấy địa chỉ khi gọi một phương thức trên biến Device không thay đổi quy tắc kiểm tra đó khi gán giá trị vào interface.

Interface còn giữ cả kiểu cụ thể lẫn giá trị bên trong. Nếu nó chứa một *Device có giá trị nil, interface vẫn biết kiểu *Device nên chưa bằng nil; trường hợp này thường gọi là typed nil. Muốn kiểm tra giá trị có đáp ứng Namer hay không, bạn dùng type assertion có hai kết quả `n, ok := v.(Namer)` để nhận false thay vì gây panic khi không khớp.

Chương trình sau đưa một con trỏ *Device nil vào biến any rồi kiểm tra Namer. Trước khi chạy, bạn hãy tách ba câu hỏi: interface có bằng nil không, assertion có thành công không, và Name xử lý con trỏ nil thế nào. Toàn bộ đoạn có thể chạy như một main.go độc lập.

## 3. Mental model

Interface là danh sách hành vi mà caller cần, không phải cây phân cấp class. Hãy đọc call site trước, rồi xem method set của value hoặc pointer nào đáp ứng được danh sách đó.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Namer interface{ Name() string }
type Device struct{}

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return "router"
}

func main() {
	var p *Device
	var v any = p
	n, ok := v.(Namer)
	fmt.Println(v == nil, ok, n.Name())
}

// Output:
// false true (nil)
```

Interface v khác nil vì vẫn chứa kiểu *Device. Assertion thành công vì kiểu ấy có phương thức Name; sau đó Name trả "(nil)" nhờ chính nhánh kiểm tra d == nil trong phương thức. Nếu phương thức không tự xử lý nil, assertion thành công cũng không bảo đảm gọi phương thức sẽ an toàn.

Ở đoạn bổ sung, v giữ số nguyên 42 chứ không phải một kiểu có Name. Dạng assertion có biến ok sẽ trả false, giúp chương trình chọn nhánh xử lý dữ liệu không phù hợp mà không bị panic. Bạn dùng lại khai báo Namer và import fmt từ ví dụ trước.

```go
var v any = 42
_, ok := v.(Namer)
fmt.Println(ok) // false
```

## 5. Why & Trade-offs

Interface nhỏ giúp bên dùng diễn đạt đúng khả năng mà nó cần, đồng thời giúp viết thành phần giả để test. Khi tạo thành phần phụ thuộc, hãy quy định rõ có chấp nhận con trỏ nil bên trong interface hay không; chỉ kiểm tra interface == nil không nhận ra mọi trường hợp ấy.

Nhúng một interface vào interface khác chỉ gộp các yêu cầu phương thức. Nó không tạo dữ liệu chung hay quan hệ lớp cha/con, và cũng khác với nhúng struct mà bạn sẽ gặp ở A10.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Interface_types](https://go.dev/ref/spec#Interface_types); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ReadName(any) bằng cách kiểm tra Namer với hai kết quả gồm giá trị và ok. Nếu đầu vào không đáp ứng Namer, hàm cần trả chuỗi rỗng cùng false. Nếu đầu vào là interface chứa con trỏ *Device nil, assertion vẫn thành công; vì Name đã tự xử lý nil, kết quả cần là "(nil)", true. Hãy giữ khác biệt giữa không có phương thức cần dùng và có phương thức nhưng receiver đang nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao Device không đáp ứng Namer nhưng *Device có? Nhúng interface có tạo kế thừa như lớp cha/con không? Khi nào interface bằng nil?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a03 contains an intentionally unfinished student exercise.
package a03

type Namer interface{ Name() string }
type Device struct{ Value string }

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}

type Named interface {
	Namer
	Valid() bool
}

var _ Namer = (*Device)(nil)

func ReadName(v any) (string, bool) {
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

ReadName trước hết kiểm tra v có đáp ứng Namer bằng dạng assertion trả thêm ok. Nếu ok là false, hàm trả chuỗi rỗng và false ngay, vì đầu vào không có khả năng đọc tên mà hàm cần. Nếu ok là true, hàm gọi n.Name và trả tên cùng true.

Không cần loại riêng typed nil trong lời giải này, vì bài đã quy định Name của *Device tự xử lý receiver nil. Do đó một interface chứa (*Device)(nil) vẫn đi qua nhánh thành công và trả "(nil)", true. Bạn không nên suy rộng cách xử lý ấy cho phương thức của kiểu khác chưa công bố rằng nó nhận nil.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}
```

### Đáp án bài tập 2

Name chỉ nằm trong tập phương thức của *Device theo khai báo hiện có. Vì thế *Device đáp ứng Namer nhưng Device không đáp ứng, dù một số lời gọi d.Name vẫn được Go tự lấy địa chỉ giúp. Interface embedding chỉ bổ sung yêu cầu phương thức, không tạo cơ chế kế thừa lớp.

Một interface bằng nil khi nó không chứa cả kiểu cụ thể lẫn giá trị. Khi chứa (*Device)(nil), nó vẫn giữ kiểu *Device nên khác nil. Lời gọi Name an toàn trong bài là do tác giả phương thức đã viết nhánh kiểm tra nil, chứ không phải do interface tự bảo vệ.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session012

go 1.25.0
```

#### `reference.go`

```go
package a03

type Namer interface{ Name() string }
type Device struct{ Value string }

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}

type Named interface {
	Namer
	Valid() bool
}

var _ Namer = (*Device)(nil)

func ReadName(v any) (string, bool) {
	n, ok := v.(Namer)
	if !ok {
		return "", false
	}
	return n.Name(), true
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a03

import (
	"fmt"
	"testing"
)

func TestReadName(t *testing.T) {
	if got, ok := ReadName(&Device{Value: "edge"}); !ok || got != "edge" {
		t.Fatal(got, ok)
	}
	for _, v := range []any{nil, 23, Device{Value: "value"}} {
		if _, ok := ReadName(v); ok {
			t.Fatal("unexpected method set", v)
		}
	}
	var d *Device
	var n Namer = d
	if n == nil {
		t.Fatal("typed nil is not nil interface")
	}
	if got, ok := ReadName(n); !ok || got != "(nil)" {
		t.Fatal(got, ok)
	}
}

func Example() {
	name, ok := ReadName(&Device{Value: "edge"})
	fmt.Println(name, ok)
	// Output:
	// edge true
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
