# Session 026 — Generics và type constraints

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách viết Unique dùng cho nhiều kiểu, giữ thứ tự và không chia sẻ mảng với input.

## 2. Fundamental concepts

Hàm tổng quát, hay generic function, dùng một tham số kiểu như T để cùng một thuật toán làm việc với nhiều kiểu dữ liệu. Unique trong bài cần loại phần tử trùng của slice int cũng như slice string hoặc kiểu string có tên riêng. Thay vì viết lại cùng vòng lặp cho từng kiểu, bạn đưa kiểu phần tử thành tham số của hàm.

Ràng buộc kiểu, gọi là constraint, nói những thao tác mà hàm được phép làm với T. Unique dùng comparable vì cần so sánh phần tử và dùng chúng làm key của map. Nếu chỉ dùng any, T còn có thể là slice hoặc map, vốn không dùng được làm key, nên trình biên dịch không có đủ bảo đảm cho thuật toán ấy.

Để giữ thứ tự đầu tiên, bạn duyệt slice nguồn theo thứ tự của nó và chỉ thêm phần tử chưa gặp vào kết quả. Map chỉ dùng để nhớ những giá trị đã thấy, không được dùng làm nguồn thứ tự của kết quả. Cách chia hai nhiệm vụ này giúp phần loại trùng và phần giữ thứ tự cùng đúng.

Ví dụ sau dùng cùng Unique cho một slice int và một slice string. Trong mỗi lần gọi, hãy đi lần lượt từng phần tử và hỏi nó đã có trong seen chưa. Chương trình có thể chạy độc lập để kiểm tra cả kết quả lẫn thứ tự.

## 3. Mental model

Generics giữ lại thông tin type khi tái sử dụng cùng một algorithm. Nếu hai hàm chỉ giống hình thức nhưng quy tắc khác nhau, type parameters không làm chúng trở thành cùng một bài toán.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func Unique[T comparable](in []T) []T {
	out := make([]T, 0, len(in))
	seen := make(map[T]bool)
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func main() {
	fmt.Println(Unique([]int{2, 1, 2}))
	fmt.Println(Unique([]string{"a", "a", "b"}))
}

// Output:
// [2 1]
// [a b]
```

Với [2 1 2], phần tử 2 đầu tiên được giữ, 1 được giữ, còn 2 sau bị bỏ vì đã có trong seen. Với hai chữ a liên tiếp, chỉ chữ a đầu được thêm, rồi đến b. Kết quả không được sắp xếp lại mà giữ đúng thứ tự lần đầu xuất hiện.

Đoạn bổ sung gọi Unique với slice nil và kiểm tra riêng độ dài cùng tình trạng nil của kết quả. Hàm tạo out bằng make ngay từ đầu nên kết quả rỗng nhưng khác nil. Bạn dùng lại Unique và import fmt từ ví dụ trước.

```go
out := Unique([]int(nil))
fmt.Println(len(out), out == nil) // 0 false
```

## 5. Why & Trade-offs

Comparable đủ để dùng phép bằng của Go, nhưng không tự nói thế nào là trùng theo nghiệp vụ. Chẳng hạn NaN không bằng chính nó nên nhiều giá trị NaN có thể vẫn còn sau khi dùng map để loại trùng. Nếu cần gom NaN hoặc so theo một trường riêng, thuật toán cần thêm quy tắc chuẩn hóa hoặc hàm tạo key.

Một struct có trường interface còn có thể chứa giá trị slice ở thời điểm chạy, gây panic khi dùng làm key. Vì vậy bạn vẫn phải biết dữ liệu thực tế có phép so sánh phù hợp hay không; constraint không thay tất cả các điều kiện của dữ liệu đầu vào.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Type_parameter_declarations](https://go.dev/ref/spec#Type_parameter_declarations); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Unique[T comparable] để loại phần tử trùng và giữ thứ tự xuất hiện đầu tiên. Kết quả phải có mảng riêng, để sửa các phần tử của slice kết quả không làm đổi slice đầu vào. Khi đầu vào nil hoặc rỗng, hàm cần trả slice rỗng nhưng khác nil. Hãy giữ lời giải dùng được cho cả int và kiểu string có tên mới, thay vì viết riêng thuật toán chỉ cho một kiểu.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao any không đủ để dùng T làm key map? Điều gì xảy ra với float64 NaN hoặc struct có trường interface chứa dữ liệu không so sánh được?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a16 contains an intentionally unfinished student exercise.
package a16

func Unique[T comparable](in []T) []T {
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

Unique tạo out bằng make với độ dài 0 và sức chứa đủ cho đầu vào, đồng thời tạo seen để đánh dấu phần tử đã gặp. Với mỗi v, hàm tra seen trước; nếu đã có thì bỏ qua lượt đó, còn chưa có thì lưu dấu và append v vào out. Vì luôn duyệt input từ đầu đến cuối, out giữ thứ tự xuất hiện đầu tiên.

Out có mảng riêng nên sửa phần tử của kết quả không sửa phần tử slice đầu vào. Việc tạo out bằng make cũng giữ yêu cầu rỗng khác nil khi input nil hoặc rỗng. Cách này copy các phần tử T; nếu T chứa dữ liệu dùng chung bên trong, mức độc lập vẫn phụ thuộc cấu trúc của kiểu ấy.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Unique[T comparable](in []T) []T {
	out := make([]T, 0, len(in))
	seen := make(map[T]struct{}, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
```

### Đáp án bài tập 2

Map cần key hỗ trợ phép so sánh bằng, nên constraint any chưa đủ để khai báo map[T]. Comparable cho phép dùng phép ấy, nhưng dữ liệu có thể còn những điểm đặc biệt như NaN, vốn không bằng chính nó. Khi nghiệp vụ muốn coi hai NaN là trùng, cần một quy tắc ngoài phép bằng mặc định.

Struct có trường interface là trường hợp cần thận trọng: kiểu struct có thể đáp ứng comparable, nhưng nếu trường interface đang giữ slice, so sánh hoặc làm key có thể panic. Lời giải phù hợp khi dữ liệu có phép bằng hợp lệ và đúng ý nghĩa cần loại trùng; yêu cầu khác cần được thể hiện bằng cách tạo key riêng.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session026

go 1.25.0
```

#### `reference.go`

```go
package a16

func Unique[T comparable](in []T) []T {
	out := make([]T, 0, len(in))
	seen := make(map[T]struct{}, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a16

import (
	"fmt"
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	if got := Unique([]int{3, 1, 3, 2, 1}); !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Fatal(got)
	}
	type ID string
	if got := Unique([]ID{"a", "a", "b"}); !reflect.DeepEqual(got, []ID{"a", "b"}) {
		t.Fatal(got)
	}
	if got := Unique[int](nil); got == nil || len(got) != 0 {
		t.Fatal("canonical empty output", got)
	}
	in := []string{"a", "b"}
	out := Unique(in)
	out[0] = "x"
	if in[0] != "a" {
		t.Fatal("output aliases input")
	}
}

func Example() {
	fmt.Println(Unique([]int{3, 1, 3, 2, 1}))
	// Output:
	// [3 1 2]
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
