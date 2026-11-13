# Session 032 — Goroutines, channels và select

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Squares` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi chia việc cho nhiều goroutine, cần biết ai gửi công việc, ai nhận và ai chịu trách nhiệm báo đã hết dữ liệu. Channel là đường truyền dữ liệu giữa các goroutine; producer là bên tạo và gửi việc, còn worker là bên nhận và xử lý. Nếu đóng channel khi vẫn còn người gửi, chương trình có thể panic.

Ví dụ đầu chỉ có một worker để thấy rõ vòng đời của jobs. Main gửi một số, đóng channel rồi chờ worker kết thúc.

## 3. Mental model

Channel là điểm trao đổi hoặc phối hợp giữa goroutines. Hãy xác định ai gửi, ai nhận, ai đóng và điều gì giúp mỗi bên thoát; một phía bỏ cuộc có thể khiến phía kia chờ mãi.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := range jobs {
			fmt.Println(n * n)
		}
	}()
	jobs <- 3
	close(jobs)
	wg.Wait()
}

// Output:
// 9
```

Trước khi tạo goroutine, wg.Add(1) ghi nhận có một công việc cần chờ. Worker dùng range jobs để nhận từng số và in bình phương; khi main đóng jobs, vòng range kết thúc và defer wg.Done báo công việc đã xong. Vì main gọi wg.Wait trước khi thoát, dòng 9 được in xong trước lúc chương trình kết thúc.

Trong pipeline có nhiều worker, nguyên tắc vẫn là bên biết chắc không còn lần gửi nào mới được đóng channel. Producer có thể đóng jobs khi đã gửi hết. Với results do nhiều worker cùng gửi, cần một bên điều phối chờ tất cả worker rồi mới đóng.

Ví dụ thứ hai: Với hai worker cùng gửi results, không để worker đầu tiên hoàn tất tự đóng channel. Bên điều phối cần chờ cả hai rồi mới đóng, để worker còn lại vẫn gửi được kết quả. Muốn giữ thứ tự đầu vào thì gửi kèm chỉ số thay vì dựa vào thứ tự dữ liệu đến.

## 5. Why & Trade-offs

Worker pool hữu ích khi cần xử lý nhiều mục mà vẫn kiểm soát số goroutine. Hãy xác định rõ ai đóng từng channel và ai chờ toàn bộ pipeline dừng. Tăng buffer chỉ thay mức độ bị chặn, không sửa được việc đóng channel quá sớm hoặc producer còn đọc input sau khi hàm đã trả.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/blog/pipelines)
- [Tài liệu chính thức 2](https://pkg.go.dev/sync)
