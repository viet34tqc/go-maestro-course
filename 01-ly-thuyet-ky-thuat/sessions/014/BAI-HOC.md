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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: The_zero_value](https://go.dev/ref/spec#The_zero_value); [Effective Go](https://go.dev/doc/effective_go).
