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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Type_parameter_declarations](https://go.dev/ref/spec#Type_parameter_declarations); [Effective Go](https://go.dev/doc/effective_go).
