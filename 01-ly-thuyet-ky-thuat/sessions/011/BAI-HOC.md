# Session 011 — Comma-ok idiom

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt key thiếu với key chứa 0 bằng kết quả bool của phép tra map.

## 2. Fundamental concepts

Khi tra map, bạn có thể nhận một kết quả là giá trị hoặc hai kết quả gồm giá trị và bool. Cách viết v, ok := m[key] thường được gọi là comma-ok. Trong phép tra này, ok cho biết key có tồn tại, còn v là dữ liệu đã lưu hoặc giá trị mặc định nếu không có key.

Sự khác nhau ấy quan trọng khi số 0 cũng là dữ liệu hợp lệ. Chẳng hạn, retry bằng 0 có thể nghĩa là không thử lại, trong khi thiếu key retry có thể nghĩa là dùng mặc định. Nếu chỉ đọc v rồi kiểm tra v != 0, chương trình đã bỏ mất thông tin giúp phân biệt hai trường hợp.

Ví dụ sau lưu số 0 cho key retry và tra thêm một key chưa tồn tại. Bạn hãy quan sát cả số được trả về lẫn cờ bool đi kèm, vì hai số giống nhau không có nghĩa hai lần tra có cùng tình trạng. Chương trình có thể chạy độc lập.

## 3. Mental model

Comma-ok đưa về hai thông tin riêng: kết quả và việc thao tác có tìm thấy đúng thứ cần không. Đọc ok trước khi quyết định value có ý nghĩa, thay vì đoán từ value rỗng.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	m := map[string]int{"retry": 0}
	a, found := m["retry"]
	b, missing := m["other"]
	fmt.Println(a, found, b, missing)
}

// Output:
// 0 true 0 false
```

Cả a và b đều bằng 0, nhưng found là true còn missing là false. Map thực sự có key retry nên lần tra đầu giữ được thông tin rằng bên cấu hình đã chọn 0. Lần tra thứ hai chỉ trả 0 như giá trị mặc định của int vì key other không có.

Cú pháp hai kết quả cũng xuất hiện khi nhận từ channel, nhưng bool ở đây mang ý nghĩa khác. Sau khi đóng channel có dữ liệu đệm, lần nhận đầu vẫn lấy dữ liệu đã gửi với ok=true; chỉ sau khi nhận hết, lần nhận mới trả false. Đoạn bổ sung dùng import fmt và chạy trong main.

```go
ch := make(chan int, 1)
ch <- 0
close(ch)
v, ok := <-ch // 0, true
_, done := <-ch // 0, false
fmt.Println(v, ok, done) // 0 true false
```

## 5. Why & Trade-offs

Bạn nên nhận thêm bool khi việc có dữ liệu hay không ảnh hưởng quyết định của chương trình. Với type assertion, bool cho biết giá trị đáp ứng kiểu được hỏi; với channel, bool cho biết đã đóng và nhận hết hay chưa. Cần đọc ý nghĩa theo thao tác đang dùng, không gán cho mọi biến ok cùng một cách hiểu.

Map nil có thể đọc mà không chặn, nhưng nhận từ channel nil sẽ chờ mãi nếu không có nhánh khác giúp thoát. Việc cả hai đều dùng nil không khiến cách vận hành của chúng giống nhau.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Index_expressions](https://go.dev/ref/spec#Index_expressions); [Effective Go](https://go.dev/doc/effective_go).
