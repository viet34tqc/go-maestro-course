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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Function_types](https://go.dev/ref/spec#Function_types); [Go official: spec#Function_literals](https://go.dev/ref/spec#Function_literals); [Go official: spec#Method_values](https://go.dev/ref/spec#Method_values).
