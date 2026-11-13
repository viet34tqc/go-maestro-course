# Session 076 — Bài tập: WebSocket, broadcast và slow consumers

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func (h *Hub) Publish(message string) int` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Publish phải dùng queue hữu hạn và không chờ client đọc mới kết thúc lời gọi. Client chậm cần bị ngắt đúng một lần, client nhanh nhận đủ messages, còn các lời gọi đồng thời không được gây race hoặc gửi vào channel đã đóng.
2. **Giải thích:** Sticky session có làm notification từ mọi backend tới được mọi browser không? Cần thêm gì khi có nhiều replica? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Nhiều goroutine broadcaster gọi `conn.WriteMessage` trên cùng connection. Khi tải cao, chương trình panic do ghi đồng thời. Ai nên là nơi duy nhất ghi connection, và các broadcaster gửi dữ liệu tới nơi đó thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"fmt"
	"sync"
)

type Hub struct {
	mu      sync.Mutex
	clients map[string]chan string
}

func NewHub() *Hub { return &Hub{clients: map[string]chan string{}} }
func (h *Hub) Join(id string, capacity int) <-chan string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old, ok := h.clients[id]; ok {
		close(old)
	}
	ch := make(chan string, capacity)
	h.clients[id] = ch
	return ch
}
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, ch := range h.clients {
		close(ch)
		delete(h.clients, id)
	}
}
func (h *Hub) Publish(message string) int { panic("exercise not implemented") }
func main() {
	h := NewHub()
	defer h.Close()
	h.Join("slow", 1)
	fmt.Println(h.Publish("one"), h.Publish("two"))
}

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
