# Session 076 — Lời giải: WebSocket, broadcast và slow consumers

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func (h *Hub) Publish(message string) int`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (h *Hub) Publish(message string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	dropped := 0
	for id, ch := range h.clients {
		select {
		case ch <- message:
		default:
			close(ch)
			delete(h.clients, id)
			dropped++
		}
	}
	return dropped
}
```

Publish giữ khóa hub khi duyệt client để việc gửi phối hợp được với Join và Close. Nó thử enqueue bằng select có default, nên client không đọc không giữ lời gọi Publish chờ mãi. Nếu queue đầy, hub đóng channel rồi xóa client dưới cùng khóa và ghi nhận một client bị ngắt. Kết quả đếm là số connection bị loại theo chính sách, không phải số message đã được browser nhận qua WebSocket thật.


## Đáp án bài tập 2

**Câu hỏi:** Sticky sessions có làm notification từ mọi backend tới mọi browser không?

Sticky session không tự phát event tới mọi browser, vì nó chỉ quyết định browser giữ connection với replica nào. Nếu một event sinh ở replica khác, nó vẫn cần broker hoặc cơ chế fan-out để tới replica có subscriber. Nếu không có đường chuyển đó, browser có thể không nhận notification dù kết nối của nó hoàn toàn khỏe.

Cũng cần quy định reconnect lấy lại trạng thái ra sao và mỗi connection được phép nghe topic nào. Test nên dùng ít nhất hai replica, để browser nối một bên rồi phát event từ bên kia. Hub trong bộ nhớ chỉ kiểm tra queue và vòng đời client trong một process, chưa chứng minh việc phân phối giữa replica.

## Đáp án bài tập 3 — Đoán kết quả

```text
0 1
```

Lần đầu queue còn một chỗ nên không ngắt ai, trả 0. Chưa có người đọc nên lần hai queue đầy; hub đóng và xóa client chậm, trả 1.

## Đáp án bài tập 4 — Tìm lỗi

Chỉ một write pump được ghi lên mỗi WebSocket connection. Các goroutine khác đưa message vào queue có giới hạn. Test nhiều goroutine publish cùng lúc, kiểm tra không ghi đồng thời trên connection và không để client chậm chặn cả hub.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session076

go 1.25.0
```

### `main.go`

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
func (h *Hub) Publish(message string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	dropped := 0
	for id, ch := range h.clients {
		select {
		case ch <- message:
		default:
			close(ch)
			delete(h.clients, id)
			dropped++
		}
	}
	return dropped
}
func main() {
	h := NewHub()
	defer h.Close()
	h.Join("slow", 1)
	fmt.Println(h.Publish("one"), h.Publish("two"))
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"sync"
	"testing"
)

func TestSlowClient(t *testing.T) {
	h := NewHub()
	defer h.Close()
	slow := h.Join("slow", 1)
	fast := h.Join("fast", 2)
	if h.Publish("a") != 0 || h.Publish("b") != 1 {
		t.Fatal("drop policy")
	}
	if <-slow != "a" {
		t.Fatal("buffer")
	}
	if _, ok := <-slow; ok {
		t.Fatal("slow not closed")
	}
	if <-fast != "a" || <-fast != "b" {
		t.Fatal("fast blocked")
	}
}
func TestConcurrent(t *testing.T) {
	h := NewHub()
	h.Join("x", 100)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); h.Publish("x") }()
	}
	wg.Wait()
	h.Close()
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
