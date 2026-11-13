# Session 034 — Concurrency và cancellation

**Nhóm:** Backend thường dùng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Map` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một request có thể phải tra nhiều mục độc lập, nên chạy đồng thời sẽ giảm thời gian chờ. Nhưng nếu mỗi mục tạo một goroutine và gọi DB ngay, đầu vào lớn có thể dùng quá nhiều kết nối. Worker pool là nhóm goroutine cố định cùng nhận công việc, giúp đặt giới hạn rõ ràng.

Ví dụ đầu chưa giới hạn số goroutine; nó chỉ minh họa cách giữ thứ tự kết quả. Mỗi goroutine được giao chỉ số riêng để biết mình phải ghi vào vị trí nào.

## 3. Mental model

Concurrency làm nhiều việc tiến triển cùng lúc nhưng không tạo ra capacity vô hạn. Hãy đếm số việc đang chạy và đang chờ; giới hạn chỉ có ích khi mọi đường khởi chạy đều đi qua nó.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	input := []int{3, 1}
	out := make([]int, len(input))
	var wg sync.WaitGroup
	for i, value := range input {
		wg.Add(1)
		go func(i, value int) {
			defer wg.Done()
			out[i] = value * value
		}(i, value)
	}
	wg.Wait()
	fmt.Println(out)
}

// Output:
// [9 1]
```

Vòng lặp truyền cả i và value vào goroutine, rồi goroutine bình phương value và ghi vào out[i]. Dù phép tính với 1 có thể xong trước phép tính với 3, hai kết quả vẫn nằm đúng vị trí tương ứng. wg.Wait chờ mọi goroutine hoàn tất trước khi main đọc out, nên chương trình luôn in [9 1].

Các goroutine ở đây ghi vào phần tử khác nhau. Nếu chúng cùng append vào một slice hoặc cùng ghi một biến lỗi, bạn cần đồng bộ riêng. Trong lab, lỗi đầu tiên được bảo vệ bằng mutex còn kết quả được ghi theo chỉ số.

Callback là hàm fn được truyền vào Map để xử lý từng giá trị.

Ví dụ thứ hai: Map có limit 4 chỉ giới hạn bốn callback trong chính lần gọi ấy. Khi 100 request cùng gọi Map, tổng số callback có thể tới 400. Vì thế giới hạn từng request và giới hạn tài nguyên dùng chung là hai bài toán cần xem riêng.

## 5. Why & Trade-offs

Dùng worker pool khi đầu vào có nhiều việc độc lập nhưng số tài nguyên đồng thời cần được giới hạn. Giới hạn của Map chỉ có phạm vi một lần gọi, nên không thay giới hạn dùng chung cho cả service. Mã lab có thể tiếp tục xử lý các mục khác sau khi ghi nhận lỗi callback; khi trả về vẫn chờ tất cả worker và trả nil result nếu có lỗi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/blog/pipelines)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
