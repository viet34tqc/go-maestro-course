# Session 033 — Synchronization primitives và memory model

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 032](../032/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `SumParallel` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Câu lệnh total += n trông ngắn nhưng gồm đọc giá trị cũ, cộng rồi ghi lại. Nếu hai goroutine làm cùng lúc mà không đồng bộ, một lần cập nhật có thể ghi đè lần kia. Data race là tình huống nhiều goroutine truy cập cùng vùng nhớ, có ít nhất một bên ghi và thiếu cơ chế đồng bộ phù hợp.

Mutex là khóa bảo vệ vùng mã chỉ cho một goroutine vào tại một thời điểm. Ví dụ đầu khóa thao tác cộng tổng; WaitGroup được dùng riêng để biết khi nào tất cả công việc đã xong.

## 3. Mental model

Mutex bảo vệ một điều kiện cần đúng trên shared state, không chỉ bảo vệ một dòng code. Đặt toàn bộ bước đọc–kiểm tra–ghi liên quan trong cùng critical section nếu chúng phải xảy ra như một thao tác.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	total := 0
	for _, n := range []int{1, 2, 3} {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			mu.Lock()
			total += n
			mu.Unlock()
		}(n)
	}
	wg.Wait()
	fmt.Println(total)
}

// Output:
// 6
```

Mỗi goroutine khóa mu trước khi đọc và sửa total, nên không có hai phép cộng cùng dùng một giá trị cũ. defer wg.Done bảo đảm bộ đếm công việc giảm khi goroutine kết thúc. Main gọi wg.Wait rồi mới in tổng, vì vậy lúc đọc total không còn worker nào đang ghi và kết quả là 6.

Cần gọi wg.Add trước câu lệnh go. Nếu chuyển Add vào trong goroutine, main có thể chạy Wait khi bộ đếm vẫn bằng 0 và trả về quá sớm. WaitGroup chỉ tổ chức việc chờ; trong lúc worker còn chạy, các reader khác vẫn phải dùng cùng mutex khi đọc total.

Ví dụ thứ hai: Nếu reader đọc total trong khi worker vẫn ghi, reader phải lấy cùng mutex dù nó không sửa dữ liệu. Memory model của Go mô tả việc các goroutine nhìn thấy thay đổi qua những mốc đồng bộ như khóa và Wait. Chỉ đợi bằng sleep không tạo ra mốc đồng bộ đó.

## 5. Why & Trade-offs

Dùng mutex khi nhiều thao tác cần nhìn thấy cùng một trạng thái được bảo vệ. Atomic phù hợp cho thao tác đơn lẻ, nhưng không tự ghép nhiều biến thành một snapshot chung. Không copy Counter hay mutex sau khi dùng; và đừng xem một lần -race xanh là bằng chứng cho các lịch chạy chưa được thực hiện.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/ref/mem)
- [Tài liệu chính thức 2](https://pkg.go.dev/sync)
- [Tài liệu chính thức 3](https://pkg.go.dev/sync/atomic)
