# Session 014 — Useful zero value

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách viết Set dùng được ngay với var. Bạn cũng sẽ biết cách chỉ tạo map lúc cần ghi.

## 2. Fundamental concepts

Một kiểu có useful zero value khi giá trị mặc định của nó đã dùng được mà không cần gọi hàm New. Với Set trong bài, bạn chỉ cần khai báo var s Set rồi có thể hỏi số phần tử, kiểm tra phần tử hoặc thêm phần tử. Điều này giúp Set thuận tiện khi là trường của một struct lớn hơn.

Map bên trong Set ban đầu là nil. Go cho phép đọc map nil và lấy độ dài của nó, nhưng ghi vào map nil sẽ panic. Vì vậy Add phải tạo map ở lần ghi đầu, còn các thao tác chỉ đọc như Has và Len có thể làm việc ngay với map đang nil; cách đợi tới lúc cần mới tạo dữ liệu được gọi là lazy initialization.

Chương trình sau bắt đầu bằng một Set chưa thêm phần tử nào. Lần Add đầu tạo map, còn lần Add thứ hai dùng lại map ấy. Bạn hãy chú ý rằng thêm cùng nhãn edge hai lần không tạo hai phần tử trong tập hợp.

## 3. Mental model

Zero value là trạng thái Go tạo ra khi bạn chưa khởi tạo thêm gì. Một type có useful zero value khi các methods biết xử lý trạng thái ấy một cách có ích; điều này phải được thiết kế, không tự đúng với mọi struct.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}

func main() {
	var s Set
	fmt.Println(len(s.values))
	s.Add("edge")
	s.Add("edge")
	fmt.Println(len(s.values))
}

// Output:
// 0
// 1
```

Độ dài lúc mới khai báo là 0, và sau hai lần thêm cùng một giá trị vẫn chỉ là 1. Map lưu mỗi key một lần, nên lần gán lại key edge thay nội dung ở key đã có chứ không tăng số key. Đây là cơ chế giúp Set loại được phần tử trùng.

Đoạn bổ sung cho thấy đọc một map nil vẫn trả giá trị mặc định của kiểu phần tử, ở đây là 0. len cũng trả 0 vì map chưa có phần tử. Đoạn này chỉ đọc map; nếu thêm lệnh ghi, bạn cần make trước.

```go
var m map[string]int
fmt.Println(m["missing"], len(m)) // 0 0
```

## 5. Why & Trade-offs

Giá trị mặc định dùng được giúp người gọi bớt một bước khởi tạo, nhưng không có nghĩa mọi dạng nil đều dùng được. var s Set tạo một struct thực sự, còn var p *Set chỉ tạo một con trỏ nil chưa trỏ tới struct nào. Phương thức truy cập trường qua p vẫn có thể panic nếu nó không được thiết kế nhận nil.

Sau khi Set đã có map, copy Set sẽ tạo hai struct cùng dùng một map. Muốn hai bản thay đổi độc lập cần một hàm Clone riêng; muốn ghi từ nhiều goroutine cần khóa hoặc một bên duy nhất quản lý map.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: The_zero_value](https://go.dev/ref/spec#The_zero_value); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Add, Has và Len sao cho chỉ khai báo var s Set là đã dùng được. Add cần tạo map ở lần đầu thật sự có ghi dữ liệu, còn các thao tác đọc phải hoạt động ngay khi map còn nil. Nếu thêm lại một giá trị đã có, số phần tử không được tăng. Chuỗi rỗng vẫn là key hợp lệ và phải được xử lý như các chuỗi khác.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. var s Set dùng được có nghĩa là var p *Set cũng dùng được không? Copy Set sau Add có tạo dữ liệu độc lập không? Có thể ghi từ nhiều goroutine không?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a07 contains an intentionally unfinished student exercise.
package a07

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	panic("exercise not implemented")
}
func (s *Set) Has(v string) bool {
	panic("exercise not implemented")
}
func (s *Set) Len() int {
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

Add kiểm tra s.values có nil hay không trước khi gán phần tử. Nếu nil, nó dùng make để tạo map rồi gán key v với giá trị struct{}{}, là giá trị rỗng chỉ dùng để đánh dấu key hiện diện. Nếu key đã có, phép gán chỉ đặt lại cùng dấu hiệu nên số phần tử không tăng.

Has dùng phép tra map có thêm kết quả bool để nhận biết key tồn tại. Len trả len của map, vốn hoạt động cả khi map nil. Vì chuỗi rỗng vẫn là key string hợp lệ, lời giải không loại riêng v == "".

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}
```

### Đáp án bài tập 2

var s Set có một struct và các trường được điền zero value, nên Add có chỗ để lưu map mới. var p *Set thì không có struct được trỏ tới; khả năng dùng zero value của Set không tự áp dụng cho con trỏ nil ấy. Nếu cần hỗ trợ nil receiver, phương thức phải công bố và xử lý riêng.

Copy Set sau Add chỉ copy thông tin trỏ đến map, nên hai Set vẫn chia sẻ dữ liệu. Chúng cũng không tự an toàn khi nhiều goroutine ghi cùng lúc. Bạn cần một bản copy map thật sự để tách dữ liệu, hoặc thêm đồng bộ nếu chủ động cho nhiều bên dùng chung.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session014

go 1.25.0
```

#### `reference.go`

```go
package a07

type Set struct{ values map[string]struct{} }

func (s *Set) Add(v string) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	s.values[v] = struct{}{}
}
func (s *Set) Has(v string) bool { _, ok := s.values[v]; return ok }
func (s *Set) Len() int          { return len(s.values) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a07

import (
	"fmt"
	"testing"
)

func TestZeroSet(t *testing.T) {
	var s Set
	if s.Has("x") || s.Len() != 0 {
		t.Fatal("zero must be empty")
	}
	s.Add("x")
	s.Add("x")
	s.Add("")
	if !s.Has("x") || !s.Has("") || s.Len() != 2 {
		t.Fatal("set semantics")
	}
}

func Example() {
	var s Set
	s.Add("edge")
	s.Add("edge")
	fmt.Println(s.Has("edge"), s.Len())
	// Output:
	// true 1
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
