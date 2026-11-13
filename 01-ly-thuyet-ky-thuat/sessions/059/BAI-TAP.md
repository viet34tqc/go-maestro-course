# Session 059 — Bài tập: Telemetry, queues và backpressure

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Admit(q *Queue, item string) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Admit không được làm số item vượt capacity và phải đếm chính xác Accepted cùng Dropped. Capacity bằng 0 phải từ chối, và điều kiện giới hạn vẫn phải đúng khi nhiều goroutine gọi cùng lúc.
2. **Giải thích:** Queue ghi audit đầy. Có nên drop rồi trả 200 để user flow không bị ảnh hưởng? Labels nào nên đưa vào metric? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Queue struct {
	mu                sync.Mutex
	Items             []string
	Capacity          int
	Accepted, Dropped int
}

func Admit(q *Queue, item string) bool {
	panic("exercise not implemented")
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
