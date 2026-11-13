# Session 001 — Syntax, scope và control flow

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách dùng biến, vòng lặp và switch để đếm trạng thái và tìm vị trí đầu tiên.

## 2. Fundamental concepts

Một biến chỉ được dùng trong phạm vi, hay scope, nơi nó được khai báo. Cú pháp := có thể tạo biến mới khi dùng trong khối con, dù bên ngoài đã có một biến cùng tên. Nếu mục đích là cập nhật biến ngoài, bạn cần dùng phép gán = thay vì vô tình tạo một biến khác.

Vòng lặp for giúp bạn đọc lần lượt các trạng thái, còn switch chọn cách xử lý cho từng chuỗi cụ thể. Summarize của bài phân biệt đúng "up" với "down" và xem mọi chuỗi khác là Unknown, kể cả "UP" viết hoa. Để đánh dấu chưa tìm thấy trạng thái up, FirstUp dùng -1 vì vị trí 0 là một kết quả tìm được hợp lệ.

Chương trình sau vừa đếm ba nhóm trạng thái vừa ghi lại vị trí up đầu tiên. Hãy theo dõi first từ -1 sang 1 ở lần gặp up đầu, rồi xem vì sao nó không bị đổi khi gặp up tiếp theo. Bạn có thể chạy chương trình hoàn chỉnh để đối chiếu từng biến được in.

## 3. Mental model

Scope giống phạm vi một tờ giấy nháp: biến được khai báo ở đâu thì chỉ dùng được trong phạm vi đó. Khi gặp :=, hãy hỏi đây là biến mới hay biến đã có; đặc biệt chú ý một block bên trong có thể che biến bên ngoài.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	first := -1
	up, down, unknown := 0, 0, 0
	for i, state := range []string{"down", "up", "UP", "up"} {
		switch state {
		case "up":
			up++
			if first == -1 {
				first = i
			}
		case "down":
			down++
		default:
			unknown++
		}
	}
	fmt.Println(up, down, unknown, first)
}

// Output:
// 2 1 1 1
```

Kết quả có hai up, một down và một trạng thái khác là UP, nên ba bộ đếm lần lượt bằng 2, 1 và 1. First bằng 1 vì đó là chỉ số đầu tiên chứa đúng chuỗi up. Điều kiện first == -1 giữ giá trị ấy nguyên vẹn ở những lần gặp up sau.

Đoạn bổ sung tạo một x mới chỉ tồn tại trong if, nên dòng in bên trong dùng 2 còn dòng bên ngoài vẫn dùng 7. Đây là ví dụ về hai biến trùng tên nhưng thuộc hai phạm vi khác nhau. Bạn đặt đoạn này trong main với import fmt.

```go
x := 7
if x := 2; x > 0 { fmt.Println(x) } // 2
fmt.Println(x) // 7
```

## 5. Why & Trade-offs

Khi chỉ có ít nhóm trạng thái cố định, switch giúp người đọc nhìn rõ nhánh nào thuộc nhóm nào và nhánh default xử lý dữ liệu còn lại. Nếu các nhóm được cấu hình hoặc mở rộng thường xuyên, map có thể phù hợp hơn nhưng vẫn cần quy tắc cho key không hợp lệ. Không tự chuyển chữ thường nếu yêu cầu hiện tại đang phân biệt hoa/thường.

Trong vòng lặp, continue chỉ bỏ phần còn lại của lượt hiện tại, còn break thoát cấu trúc vòng lặp hoặc switch gần nhất. Khi thêm các lệnh ấy, hãy xác định chính xác phần nào sẽ không còn chạy để tránh bỏ sót cập nhật bộ đếm.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Short_variable_declarations](https://go.dev/ref/spec#Short_variable_declarations); [Go official: spec#For_statements](https://go.dev/ref/spec#For_statements).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Summarize để đếm chính xác các chuỗi "up" và "down", có phân biệt chữ hoa/thường. Mọi chuỗi khác, kể cả "UP", cần được đếm trong Unknown. FirstUp phải giữ chỉ số của "up" đầu tiên; nếu không có "up", trường ấy cần bằng -1. Hàm chỉ đọc dữ liệu đầu vào và không được sửa các phần tử trong slice statuses.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có nên gọi strings.ToLower ngay trong Summarize? Với ba nhóm trạng thái, switch hay map dễ hiểu hơn? Nếu yêu cầu thay đổi thì chọn cách nào?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
x := 7
if x := 2; x > 0 { fmt.Println(x) }
for i := 0; i < 3; i++ { if i == 1 { continue }; fmt.Print(i) }
fmt.Println("", x)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
first := -1
for i, state := range []string{"up", "down"} {
    if state == "up" { first := i; _ = first }
}
fmt.Println(first)
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a17 contains the student exercise.
package a17

type Summary struct {
	Up, Down, Unknown int
	FirstUp           int
}

func Summarize(statuses []string) Summary {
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

Summarize tạo Summary với FirstUp=-1 trước khi duyệt input. Mỗi chuỗi đi qua switch để tăng đúng một bộ đếm: Up cho "up", Down cho "down", còn lại là Unknown. Khi gặp "up", hàm chỉ lưu chỉ số nếu FirstUp vẫn bằng -1, nên lần xuất hiện đầu không bị ghi đè.

Vòng lặp chỉ đọc statuses và cập nhật result, không gán lại phần tử đầu vào. Với slice nil hoặc rỗng, không có lượt lặp nào nên các bộ đếm giữ 0 và FirstUp giữ -1. Như vậy cùng một khởi tạo đã mô tả đúng cả trường hợp chưa có dữ liệu lẫn chưa tìm thấy up.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Summarize(statuses []string) Summary {
	result := Summary{FirstUp: -1}
	for i, state := range statuses {
		switch state {
		case "up":
			result.Up++
			if result.FirstUp == -1 {
				result.FirstUp = i
			}
		case "down":
			result.Down++
		default:
			result.Unknown++
		}
	}
	return result
}
```

### Đáp án bài tập 2

Gọi ToLower ngay trong Summarize sẽ làm "UP" được tính như "up", khác quy tắc mà bài đang yêu cầu. Nếu hệ thống sau này cho phép nhiều cách viết cùng nghĩa, bạn có thể thêm bước chuẩn hóa riêng với test diễn tả thay đổi đó. Không nên để một hàm đếm âm thầm thay ý nghĩa dữ liệu.

Switch phù hợp với ba nhóm đã biết vì nhánh mặc định thể hiện rõ Unknown. Map phù hợp hơn khi nhóm có thể thay đổi, nhưng không tự loại bỏ việc kiểm tra dữ liệu. FirstUp dùng -1 để bên gọi không nhầm chưa tìm được với kết quả ở vị trí 0.


### Đáp án bài tập 3 (đoán kết quả)

Chương trình in hai dòng là `2` và `02 7`. Trong if, cú pháp x := 2 tạo một biến x riêng chỉ dùng trong khối ấy, nên dòng Println đầu in 2. Biến x bên ngoài không bị gán lại và vẫn giữ 7.

Trong vòng lặp, continue bỏ lượt i=1 trước khi tới Print. Hai lượt còn lại gọi Print với 0 rồi 2 nên tạo phần chữ 02 trên cùng dòng; Println cuối mới thêm khoảng trắng và số 7. Vì vậy không có một dòng riêng cho từng chỉ số.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in -1 vì first := i trong if khai báo một biến first mới ở khối con. Biến first bên ngoài, là biến được Println sử dụng, chưa từng được gán lại nên vẫn giữ -1. Để sửa, bạn cần dùng first = i nhằm cập nhật biến đã có.

Nếu mục tiêu là vị trí up đầu tiên, còn cần điều kiện first == -1 trước khi gán; nếu không, một up xuất hiện sau có thể ghi đè vị trí cũ. Sau khi đổi sang phép gán, dòng _ = first dùng để tránh lỗi biến không dùng trong đoạn sai không còn cần thiết.

Một cách sửa cụ thể là:

```go
first := -1
for i, state := range []string{"up", "down"} {
    if state == "up" && first == -1 { first = i }
}
fmt.Println(first) // 0
```

Bạn có thể chạy các test trong phần tests của [bài học](../001/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session001

go 1.25.0
```

#### `reference.go`

```go
// Package a17 demonstrates Syntax, variables, scope và control flow.
package a17

type Summary struct {
	Up, Down, Unknown int
	FirstUp           int
}

func Summarize(statuses []string) Summary {
	result := Summary{FirstUp: -1}
	for i, state := range statuses {
		switch state {
		case "up":
			result.Up++
			if result.FirstUp == -1 {
				result.FirstUp = i
			}
		case "down":
			result.Down++
		default:
			result.Unknown++
		}
	}
	return result
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a17

import (
	"fmt"
	"testing"
)

func TestSummary(t *testing.T) {
	cases := []struct {
		in   []string
		want Summary
	}{
		{nil, Summary{FirstUp: -1}}, {[]string{}, Summary{FirstUp: -1}},
		{[]string{"down", "up", "UP", "up", ""}, Summary{Up: 2, Down: 1, Unknown: 2, FirstUp: 1}},
		{[]string{"up"}, Summary{Up: 1, FirstUp: 0}},
	}
	for _, tc := range cases {
		if got := Summarize(tc.in); got != tc.want {
			t.Errorf("%v: got %+v want %+v", tc.in, got, tc.want)
		}
	}
}

func Example() {
	s := Summarize([]string{"down", "up", "unknown", "up"})
	fmt.Println(s.Up, s.Down, s.Unknown, s.FirstUp)
	// Output:
	// 2 1 1 1
}

func TestDoesNotMutateInput(t *testing.T) {
	in := []string{"UP", "up", "down"}
	Summarize(in)
	if in[0] != "UP" || in[1] != "up" || in[2] != "down" {
		t.Fatal("input changed", in)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
