# Session 005 — Zero value, nil và data presence

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách dùng pointer trong Patch để phân biệt giữ nguyên với đặt false hoặc xóa Tags.

## 2. Fundamental concepts

Một giá trị mặc định như false chưa đủ để cho biết bên gọi muốn thay đổi gì. Trong một Patch, false có thể nghĩa là tắt tính năng, nhưng cũng có thể chỉ xuất hiện vì bên gọi không điền trường. Bài dùng pointer để giữ dấu hiệu đã cung cấp: nil pointer nghĩa là giữ nguyên, còn pointer tới false nghĩa là chủ động tắt Enabled.

Tags còn có hai dạng đều dài 0 là slice nil và slice rỗng khác nil. Pointer tới nil slice yêu cầu đặt Tags về nil, trong khi pointer tới slice rỗng yêu cầu giữ một danh sách rỗng khác nil. Khi Apply trả Settings mới, nó còn phải copy dữ liệu đã chọn để bản kết quả không tiếp tục dùng chung mảng với base hoặc patch.

Với error interface, nil cũng cần được đọc cẩn thận. Một con trỏ lỗi nil khi đưa vào interface vẫn mang kiểu cụ thể, nên interface ấy khác nil; đó là typed nil. ValidateName cần trả nil trực tiếp khi hợp lệ để bên gọi không nhận nhầm một error khác nil.

Ví dụ sau so sánh hai slice cùng có độ dài 0 và một error chứa con trỏ nil. Hãy quan sát riêng độ dài, phép so slice với nil và phép so error với nil. Chúng trả lời các câu hỏi khác nhau, dù dữ liệu có vẻ đều đang rỗng.

## 3. Mental model

Không có dữ liệu và có dữ liệu mang giá trị 0 là hai thông điệp khác nhau. Khi thiết kế type, hãy hỏi caller có cần phân biệt hai trường hợp này không, rồi mới chọn value, pointer hoặc một kiểu biểu diễn presence.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type ValidationError struct{}

func (*ValidationError) Error() string { return "invalid" }

func main() {
	var tags []string
	empty := []string{}
	var p *ValidationError
	var err error = p
	fmt.Println(len(tags), len(empty), tags == nil, empty == nil, err == nil)
}

// Output:
// 0 0 true false false
```

Hai độ dài đều bằng 0 nhưng chỉ tags là nil; empty đã được tạo thành một slice rỗng khác nil. Error err khác nil vì nó đang giữ kiểu *ValidationError cùng giá trị pointer nil. Việc Error của kiểu đó có thể nhận nil không thay đổi kết quả so sánh interface.

Đoạn bổ sung đặt false vào một biến rồi lấy địa chỉ của nó. p khác nil cho biết giá trị đã được cung cấp, còn *p=false mới là lựa chọn cần ghi. Bạn đặt đoạn này trong main để thấy vì sao pointer giữ được cả sự hiện diện lẫn giá trị.

```go
enabled := false
p := &enabled
fmt.Println(p != nil, *p) // true false: có cung cấp giá trị false
```

## 5. Why & Trade-offs

Pointer trong một API Go có thể đủ để diễn đạt giữ nguyên hoặc đặt một giá trị mới. Nhưng khi decode JSON vào struct mới, cả trường bị thiếu lẫn trường null thường đều tạo pointer nil, nên pointer đơn thuần không giữ đủ ba trạng thái của JSON. Nếu API cần phân biệt chúng, hãy dùng kiểu có cờ Present/Valid và cách đọc JSON phù hợp.

Copy Tags cần thêm bộ nhớ nhưng giúp bên gọi sửa kết quả mà không ảnh hưởng nguồn. Cần giữ riêng nil với rỗng khác nil trong bài này, nên cách clone không được vô tình biến mọi slice rỗng thành nil. Quy tắc ấy thuộc yêu cầu của Apply, không phải yêu cầu mặc định cho mọi slice trong Go.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#The_zero_value](https://go.dev/ref/spec#The_zero_value); [Go official: faq#nil_error](https://go.dev/doc/faq#nil_error); [Go official: json@go1.25.0](https://pkg.go.dev/encoding/json@go1.25.0).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Apply để pointer nil trong Patch có nghĩa là giữ nguyên trường tương ứng. Pointer tới false phải thực sự tắt Enabled, không được bị bỏ qua chỉ vì giá trị là false. Với Tags, pointer tới nil slice cần đặt kết quả về nil, còn pointer tới slice rỗng khác nil phải giữ đúng dạng rỗng khác nil ấy. Tags trong kết quả phải được tách khỏi cả base lẫn patch để sửa bên này không tác động bên kia.

   ValidateName cần trả một error interface nil thật khi tên không rỗng. Nếu tên rỗng, hàm trả lỗi có dữ liệu thật; không trả biến con trỏ lỗi nil qua interface trên đường thành công.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Pointer trong struct có đủ để phân biệt JSON thiếu trường với JSON null không? Khi nào cần kiểu Option[T] giữ thêm cờ đã cung cấp?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
var tags []string
empty := []string{}
var p *ValidationError
var err error = p
fmt.Println(len(tags), len(empty), tags == nil, empty == nil, err == nil)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func brokenName(name string) error {
    var e *ValidationError
    if name == "" { e = &ValidationError{Message:"empty"} }
    return e
}
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a20 contains the student exercise.
package a20

type Settings struct {
	Enabled bool
	Tags    []string
}
type Patch struct {
	Enabled *bool
	Tags    *[]string
}
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	panic("exercise not implemented")
}
func ValidateName(name string) error {
	panic("exercise not implemented")
}
func Apply(base Settings, patch Patch) Settings {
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

Apply bắt đầu từ bản sao base rồi tách Tags của base nếu Tags khác nil. Việc dùng []string{} khi copy giữ được một slice rỗng khác nil; trường hợp base.Tags nil được để nguyên. Nếu patch.Enabled khác nil, hàm lấy đúng giá trị được trỏ tới, kể cả false, thay vì chỉ cập nhật khi giá trị là true.

Nếu patch.Tags không nil, hàm xét slice mà pointer ấy trỏ tới. Slice nil đặt out.Tags về nil, còn slice khác nil được copy sang mảng riêng bằng append. ValidateName ở mã đầy đủ trả con trỏ lỗi thật khi tên rỗng và return nil trực tiếp khi hợp lệ, tránh đưa một con trỏ lỗi nil vào interface.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Apply(base Settings, patch Patch) Settings {
	out := base
	if base.Tags != nil {
		out.Tags = append([]string{}, base.Tags...)
	}
	if patch.Enabled != nil {
		out.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		if *patch.Tags == nil {
			out.Tags = nil
		} else {
			out.Tags = append([]string{}, (*patch.Tags)...)
		}
	}
	return out
}
```

### Đáp án bài tập 2

Pointer bool giúp phân biệt không cung cấp trong API Go với cung cấp false, nhưng không tự phân biệt JSON thiếu trường và JSON null sau khi đọc vào struct mới. Muốn giữ cả ba trạng thái, bạn cần thêm cờ nhận biết trường đã xuất hiện và cờ biểu thị null, hoặc tự viết UnmarshalJSON. Option[T] có ích khi nó diễn đạt được những trạng thái mà kiểu gốc không chứa.

ValidateName phải trả nil interface thật trên đường thành công. Nếu return một biến *ValidationError đang nil, phép chuyển vào error vẫn giữ kiểu *ValidationError nên err != nil. Thêm nil check trong Error chỉ giúp lời gọi Error an toàn hơn, không sửa được lỗi nhận diện ấy.


### Đáp án bài tập 3 (đoán kết quả)

Kết quả là `0 0 true false false`. Slice tags nil và slice empty đều chưa có phần tử nên cùng có len bằng 0. Tuy nhiên, empty được tạo bằng literal slice rỗng khác nil, nên hai phép kiểm tra với nil cho hai kết quả khác nhau.

Biến err chứa kiểu *ValidationError cùng một con trỏ nil. Nó vẫn có kiểu cụ thể bên trong nên err == nil cho false. Kết quả này không phụ thuộc việc phương thức Error có tự xử lý receiver nil hay không.

### Đáp án bài tập 4 (tìm lỗi)

Khi name hợp lệ, biến e trong đoạn sai vẫn là con trỏ nil. Return e chuyển nó vào error interface cùng kiểu *ValidationError, nên bên gọi nhận err != nil dù tác giả muốn báo thành công. Việc Error có nhánh kiểm tra nil không thay đổi phép so interface này.

Hãy return nil trực tiếp trên đường hợp lệ và chỉ trả con trỏ lỗi có dữ liệu ở đường tên rỗng. Cách viết hai nhánh làm rõ có tạo lỗi hay không, thay vì để phép chuyển con trỏ nil vào interface làm mất ý nghĩa thành công.

Một cách sửa cụ thể là:

```go
func fixedName(name string) error {
    if name == "" { return &ValidationError{Message:"empty"} }
    return nil
}
```

Bạn có thể chạy các test trong phần tests của [bài học](../005/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session005

go 1.25.0
```

#### `reference.go`

```go
// Package a20 demonstrates Zero value, nil, presence và typed nil.
package a20

type Settings struct {
	Enabled bool
	Tags    []string
}
type Patch struct {
	Enabled *bool
	Tags    *[]string
}
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	if e == nil {
		return "<nil validation error>"
	}
	return e.Message
}
func ValidateName(name string) error {
	if name == "" {
		return &ValidationError{Message: "empty name"}
	}
	return nil
}
func Apply(base Settings, patch Patch) Settings {
	out := base
	if base.Tags != nil {
		out.Tags = append([]string{}, base.Tags...)
	}
	if patch.Enabled != nil {
		out.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		if *patch.Tags == nil {
			out.Tags = nil
		} else {
			out.Tags = append([]string{}, (*patch.Tags)...)
		}
	}
	return out
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a20

import (
	"fmt"
	"testing"
)

func TestPresence(t *testing.T) {
	if err := ValidateName("ok"); err != nil {
		t.Fatal("typed nil error", err)
	}
	if err := ValidateName(""); err == nil {
		t.Fatal("missing validation")
	}
	base := Settings{Enabled: true, Tags: []string{"old"}}
	got := Apply(base, Patch{})
	got.Tags[0] = "new"
	if !got.Enabled || base.Tags[0] != "old" {
		t.Fatal("absent field or alias bug")
	}
	off := false
	empty := []string{}
	got = Apply(base, Patch{Enabled: &off, Tags: &empty})
	if got.Enabled || got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal(got)
	}
	var absent []string
	got = Apply(base, Patch{Tags: &absent})
	if got.Tags != nil {
		t.Fatal("nil not preserved")
	}
	tags := []string{"x"}
	got = Apply(base, Patch{Tags: &tags})
	got.Tags[0] = "y"
	if tags[0] != "x" {
		t.Fatal("patch slice shared")
	}
	if Apply(Settings{}, Patch{}).Tags != nil {
		t.Fatal("zero nil changed")
	}
}

func Example() {
	off := false
	s := Apply(Settings{Enabled: true}, Patch{Enabled: &off})
	fmt.Println(s.Enabled, s.Tags == nil)
	var e *ValidationError
	var err error = e
	fmt.Println(e == nil, err == nil)
	// Output:
	// false true
	// true false
}

func TestEmptyBasePreserved(t *testing.T) {
	got := Apply(Settings{Tags: []string{}}, Patch{})
	if got.Tags == nil || len(got.Tags) != 0 {
		t.Fatal("non-nil empty became nil")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
