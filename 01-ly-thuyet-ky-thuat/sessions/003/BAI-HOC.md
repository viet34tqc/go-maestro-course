# Session 003 — Functions, closures, variadic và method values

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách truyền hàm làm callback. Bạn cũng sẽ biết cách giải thích biến được closure và method value giữ lại.

## 2. Fundamental concepts

Trong Go, một hàm cũng là giá trị: bạn có thể giữ nó trong biến, truyền vào hàm khác hoặc trả nó từ một hàm. Một hàm nhận để gọi lại thường được gọi là callback; MapLabels dùng callback để người gọi quyết định cách tạo từng nhãn. Cách này giúp hàm điều phối không phải biết trước mọi quy tắc sửa nhãn.

Closure là hàm giữ liên hệ với biến ở phạm vi bên ngoài nó. NewSequence tạo một closure giữ bộ đếm qua nhiều lần gọi, và mỗi lần tạo sequence sẽ có bộ đếm riêng. Method value như f := l.Label cũng giữ receiver tại lúc tạo f; khi phương thức nhận receiver bằng giá trị, f giữ bản sao receiver lúc đó, chứ không tự đọc lại l mới sau này.

Ví dụ dưới tạo f khi Prefix còn là a:, sau đó đổi Prefix của l thành b:. Cùng lúc, seq được gọi hai lần để bạn quan sát biến bộ đếm được giữ lại. Bạn có thể chạy nguyên chương trình và theo riêng bản sao receiver của f với biến đang được seq nhớ.

## 3. Mental model

Function là một thao tác có đầu vào và đầu ra; closure còn mang theo các biến ở scope bên ngoài. Hãy theo dõi biến mà closure giữ, thay vì hình dung nó luôn chụp một bản sao tại thời điểm tạo.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string { return l.Prefix + s }
func NewSequence(n int) func() int {
	return func() int { out := n; n++; return out }
}

func main() {
	l := Labeler{Prefix: "a:"}
	f := l.Label
	l.Prefix = "b:"
	seq := NewSequence(0)
	fmt.Println(f("x"), seq(), seq())
}

// Output:
// a:x 0 1
```

f vẫn tạo nhãn a:x vì nó đã giữ bản sao Labeler từ lúc Prefix là a:. Sequence lần lượt trả 0 rồi 1 vì mỗi lần gọi lấy giá trị hiện tại và tăng biến n cho lần kế. Hai cơ chế giữ dữ liệu này đều gắn với hàm nhưng không có nghĩa chúng luôn cùng giữ một loại bản sao.

Đoạn bổ sung tạo hai sequence từ cùng số 5. Gọi a hai lần làm bộ đếm của a tiến lên, còn lần đầu gọi b vẫn trả 5 vì b có biến riêng. Bạn đặt đoạn này trong main và dùng lại NewSequence với import fmt.

```go
a, b := NewSequence(5), NewSequence(5)
fmt.Println(a(), a(), b()) // 5 6 5
```

## 5. Why & Trade-offs

Một function parameter phù hợp khi thành phần cần đúng một thao tác, như lấy giờ hoặc sửa nhãn. Khi một thành phần có nhiều thao tác liên quan và cùng vòng đời, interface có thể diễn đạt rõ hơn. Dù chọn kiểu nào, hãy công bố thứ tự gọi, cách xử lý lỗi và quyền sửa dữ liệu.

Closure có biến thay đổi không tự an toàn khi được nhiều goroutine gọi cùng lúc. Với vòng lặp, := trong range tạo biến từng lượt trên Go 1.25, nhưng = vào biến khai báo ngoài vẫn làm các closure giữ cùng biến ấy. Cần xét đúng cú pháp thay vì chỉ nhớ một quy tắc chung rằng vòng lặp đã được sửa.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Function_types](https://go.dev/ref/spec#Function_types); [Go official: spec#Function_literals](https://go.dev/ref/spec#Function_literals); [Go official: spec#Method_values](https://go.dev/ref/spec#Method_values).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành NewSequence, Labeler.Label và MapLabels. Mỗi sequence được tạo cần giữ bộ đếm riêng, còn Label phải dùng value receiver như yêu cầu. MapLabels nhận nhiều chuỗi qua ...string và gọi callback theo đúng thứ tự các chuỗi đó. Khi callback gặp lỗi đầu tiên, hàm phải dừng, trả nil slice và lỗi được bọc bằng %w thay vì trả danh sách làm dở.

   Callback nil luôn là lỗi, kể cả khi không có chuỗi đầu vào. Nếu callback hợp lệ nhưng không có chuỗi nào để xử lý, MapLabels vẫn cần thành công và trả slice rỗng khác nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Khi nào truyền một hàm là đủ, khi nào cần interface? Bộ đếm trong closure có an toàn khi nhiều goroutine cùng gọi không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
l := Labeler{Prefix:"a:"}
f := l.Label
l.Prefix = "b:"
seq := NewSequence(0)
fmt.Println(f("x"), seq(), seq())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func broken(inputs []string) []func() string {
    var current string
    var fs []func() string
    for _, current = range inputs { fs = append(fs, func() string { return current }) }
    return fs
}
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a19 contains the student exercise.
package a19

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string {
	panic("exercise not implemented")
}
func NewSequence(start int) func() int {
	panic("exercise not implemented")
}
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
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

MapLabels kiểm tra callback khác nil ngay từ đầu, kể cả khi không có input, vì thiếu callback là lỗi cấu hình của lời gọi. Sau đó nó tạo out bằng make để trường hợp không có chuỗi vẫn trả slice rỗng khác nil. Mỗi input được chuyển cho callback theo thứ tự, và kết quả hợp lệ được thêm vào out.

Khi callback trả lỗi, hàm dừng ngay và trả nil slice cùng lỗi bọc %w có chỉ số của input. Nó không trả danh sách làm dở khiến người gọi tưởng công việc đã hoàn tất. NewSequence trong mã đầy đủ giữ biến đếm riêng cho mỗi lần tạo, còn Label dùng value receiver để method value lưu được bản sao đúng như ví dụ.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	if normalize == nil {
		return nil, fmt.Errorf("nil normalizer")
	}
	out := make([]string, 0, len(inputs))
	for i, s := range inputs {
		v, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
		out = append(out, v)
	}
	return out, nil
}
```

### Đáp án bài tập 2

Truyền một hàm giúp diễn đạt gọn một thao tác độc lập và cho test thay bằng hàm giả dễ dàng. Nếu nhiều phương thức cùng mô tả một thành phần, interface có thể giữ yêu cầu chung rõ hơn một nhóm callback rời rạc. Không cần tạo interface chỉ vì muốn truyền một hàm lấy giờ.

Sequence đọc rồi tăng cùng một biến qua mỗi lần gọi, nên gọi đồng thời mà không bảo vệ sẽ gây race. Muốn dùng chung giữa goroutine cần khóa hoặc cơ chế atomic cùng quy tắc tràn số phù hợp. Tham số ...string chỉ giúp cách gọi thuận tiện; bên trong MapLabels nó vẫn được xử lý như slice theo thứ tự.


### Đáp án bài tập 3 (đoán kết quả)

Chương trình in `a:x 0 1`. Khi f := l.Label được tạo, Label dùng value receiver nên f giữ bản sao l có Prefix bằng a:. Việc đổi l.Prefix về sau chỉ sửa l hiện tại, không thay bản receiver mà f đã giữ.

Sequence giữ biến đếm trong closure qua các lần gọi. Lần đầu nó lấy 0 rồi tăng biến bên trong; lần sau nó lấy 1 rồi lại tăng. Do đó hai lời gọi liên tiếp trong Println không khởi động lại bộ đếm từ 0.

### Đáp án bài tập 4 (tìm lỗi)

Với inputs gồm "a" và "b", các callback trong đoạn sai đều trả "b". Vòng lặp đang gán bằng = vào biến current đã khai báo bên ngoài, nên mọi closure giữ cùng một biến và đọc giá trị cuối cùng của nó lúc được gọi. Không có bản sao riêng cho từng callback trong cách viết ấy.

Trên Go 1.25, dùng for _, current := range inputs tạo biến của từng lượt và giúp mỗi closure nhớ giá trị của lượt đó. Bạn cũng có thể tạo một biến cục bộ mới trong lượt trước khi tạo closure. Quy tắc tạo biến mỗi lượt không áp dụng cho cách gán = vào biến đã tồn tại.

Một cách sửa cụ thể là:

```go
func fixed(inputs []string) []func() string {
    fs := make([]func() string, 0, len(inputs))
    for _, current := range inputs {
        fs = append(fs, func() string { return current })
    }
    return fs
}
// fixed([]string{"a", "b"})[0]() == "a" on Go 1.25.
```

Bạn có thể chạy các test trong phần tests của [bài học](../003/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session003

go 1.25.0
```

#### `reference.go`

```go
// Package a19 demonstrates Functions, closures, method values và callback injection.
package a19

import (
	"fmt"
)

type Labeler struct{ Prefix string }

func (l Labeler) Label(s string) string { return l.Prefix + s }
func NewSequence(start int) func() int  { return func() int { n := start; start++; return n } }
func MapLabels(normalize func(string) (string, error), inputs ...string) ([]string, error) {
	if normalize == nil {
		return nil, fmt.Errorf("nil normalizer")
	}
	out := make([]string, 0, len(inputs))
	for i, s := range inputs {
		v, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
		out = append(out, v)
	}
	return out, nil
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a19

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCallbacks(t *testing.T) {
	seq := NewSequence(4)
	other := NewSequence(4)
	if seq() != 4 || seq() != 5 || other() != 4 {
		t.Fatal("closure state leaked")
	}
	l := Labeler{Prefix: "a:"}
	bound := l.Label
	l.Prefix = "b:"
	if bound("x") != "a:x" {
		t.Fatal("value receiver was not captured")
	}
	sentinel := errors.New("stop")
	calls := 0
	got, err := MapLabels(func(s string) (string, error) {
		calls++
		if s == "bad" {
			return "", sentinel
		}
		return strings.ToUpper(s), nil
	}, "ok", "bad", "later")
	if got != nil || !errors.Is(err, sentinel) || calls != 2 {
		t.Fatal(got, err, calls)
	}
	got, err = MapLabels(func(s string) (string, error) { return s + "!", nil }, "a", "b")
	if err != nil || !reflect.DeepEqual(got, []string{"a!", "b!"}) {
		t.Fatal(got, err)
	}
	got, err = MapLabels(func(s string) (string, error) { return s, nil })
	if err != nil || got == nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if _, err := MapLabels(nil); err == nil {
		t.Fatal("nil callback accepted")
	}
}

func Example() {
	next := NewSequence(10)
	fmt.Println(next(), next())
	l := Labeler{Prefix: "dev:"}
	f := l.Label
	l.Prefix = "new:"
	fmt.Println(f("42"))
	// Output:
	// 10 11
	// dev:42
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
