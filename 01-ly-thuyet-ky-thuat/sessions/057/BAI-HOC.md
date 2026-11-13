# Session 057 — Bounded fan-out và partial success

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết FanOut để gọi nhiều job với số worker hữu hạn mà vẫn giữ thứ tự kết quả. Bạn cần phân biệt provider trả rỗng thành công với provider chưa trả lời được, rồi giải thích API nên thể hiện phần dữ liệu còn thiếu ra sao.

## 2. Fundamental concepts

Một endpoint tổng hợp có thể cần gọi AO, CloudCheck và một provider khác trước khi trả response. Fan-out là cách tách công việc thành nhiều lời gọi như vậy. Nếu tạo một goroutine cho mọi phần tử mà không giới hạn, một request lớn có thể làm cạn connection pool và đẩy tải sang upstream. Giới hạn worker giúp kiểm soát số cuộc gọi đang chạy, nhưng tổng tải từ nhiều request và số việc đang đợi cũng phải có giới hạn riêng.

Khi các provider trả kết quả khác nhau, API cần nói rõ có cho phép kết quả một phần hay không. Ví dụ A trả một thiết bị, B timeout, C trả danh sách rỗng: C đã trả lời thành công rằng không có dữ liệu, còn B chưa cho biết có dữ liệu hay không. Nếu API cho partial success, response giữ dữ liệu A và lỗi B theo từng provider thay vì đổi timeout thành danh sách rỗng. Nếu API cần đủ dữ liệu để tránh hiểu sai, nó có thể từ chối toàn bộ theo quy tắc đã thống nhất.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Fan-out chia request thành nhiều nhánh; mỗi nhánh tiêu tốn thời gian và capacity. Trước khi chạy, hãy quyết định dữ liệu nào bắt buộc, dữ liệu nào được thiếu và cách nói rõ phần thiếu với caller.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	type result struct {
		provider string
		count    int
		failed   bool
	}
	results := []result{{"a", 1, false}, {"b", 0, true}, {"c", 0, false}}
	for _, r := range results {
		if r.failed {
			fmt.Println(r.provider, "timeout")
			continue
		}
		fmt.Println(r.provider, r.count)
	}
}

// Output:
// a 1
// b timeout
// c 0
```

Ba dòng output giữ được sự khác nhau giữa có một bản ghi, timeout và có không bản ghi. Hàm trong lab còn giữ đúng thứ tự job đầu vào, dù chúng hoàn tất khác thứ tự; mỗi worker ghi vào vị trí của riêng mình rồi caller chờ tất cả xong. Context được truyền vào job không tự giết goroutine đang treo. Adapter phải dùng timeout và truyền context tới HTTP hoặc database API có hỗ trợ hủy để việc giới hạn worker không trở thành chờ vô hạn.

## 5. Why & Trade-offs

Fan-out phù hợp khi một response thật sự cần dữ liệu của nhiều provider. Trước khi cho trả kết quả một phần, người thiết kế cần biết người dùng có hiểu response chưa đầy đủ hay sẽ ra quyết định sai từ phần thiếu. Đồng thời, giới hạn worker cần đi cùng giới hạn hàng chờ và timeout, vì một cuộc gọi treo vẫn giữ tài nguyên dù số goroutine đã được khống chế.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/pipelines).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
