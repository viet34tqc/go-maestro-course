# Session 026 — Lời giải: Generics và type constraints

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Map cần key hỗ trợ phép so sánh bằng, nên constraint any chưa đủ để khai báo map[T]. Comparable cho phép dùng phép ấy, nhưng dữ liệu có thể còn những điểm đặc biệt như NaN, vốn không bằng chính nó. Khi nghiệp vụ muốn coi hai NaN là trùng, cần một quy tắc ngoài phép bằng mặc định.

Struct có trường interface là trường hợp cần thận trọng: kiểu struct có thể đáp ứng comparable, nhưng nếu trường interface đang giữ slice, so sánh hoặc làm key có thể panic. Lời giải phù hợp khi dữ liệu có phép bằng hợp lệ và đúng ý nghĩa cần loại trùng; yêu cầu khác cần được thể hiện bằng cách tạo key riêng.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session026

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
