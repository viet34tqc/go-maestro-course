# Session 076 — WebSocket, broadcast và slow consumers

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ gửi notification tới nhiều client mà không để một client chậm giữ cả nhóm. Qua Publish, bạn cần quản lý queue hữu hạn, việc đóng client và giới hạn ai được ghi một WebSocket connection.

## 2. Fundamental concepts

Một notification có thể cần gửi tới nhiều browser qua WebSocket trong lúc vài browser có mạng chậm. Nếu broadcaster chờ từng browser ghi xong, một client chậm có thể giữ cả nhóm không nhận được cập nhật. Hub quản lý những connection và queue riêng để việc phát event không phụ thuộc tốc độ ghi trực tiếp của từng socket. Mỗi queue phải có giới hạn để client không đọc không giữ bộ nhớ mãi.

Lab chọn chính sách ngắt client khi queue đầy, thay vì chờ hoặc bỏ một message mà vẫn giữ connection. Send, close và xóa client đều nằm dưới cùng mutex để không có goroutine gửi vào channel vừa bị đóng. Với WebSocket thật, mỗi connection nên có một write pump, tức goroutine duy nhất ghi socket; các broadcaster chỉ đưa message vào queue của nó. Reader, writer và đăng ký trong hub cần được dừng, đợi kết thúc và dọn khi disconnect hoặc shutdown.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Một broadcaster phải quản lý tốc độ riêng của từng subscriber. Nếu một consumer chậm có thể chặn cả vòng gửi, những consumers khỏe cũng bị kéo chậm; policy bỏ dữ liệu hoặc disconnect cần được chọn rõ.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	client := make(chan string, 1)
	for _, message := range []string{"one", "two"} {
		select {
		case client <- message:
			fmt.Println("queued", message)
		default:
			fmt.Println("disconnect")
			close(client)
		}
	}
}

// Output:
// queued one
// disconnect
```

Queue chứa được one nhưng không có ai đọc trước two, nên chương trình báo disconnect khi message thứ hai tới. Chính sách này làm client biết cần kết nối lại hoặc đồng bộ trạng thái thay vì để queue tăng vô hạn. Sticky session chỉ giữ browser nối tới một replica, không tự chuyển event từ replica khác sang nó. Khi chạy nhiều replica cần broker hoặc cách fan-out phù hợp, đồng thời quy định auth topic, reconnect và cách lấy lại trạng thái đã bỏ lỡ.

## 5. Why & Trade-offs

WebSocket phù hợp khi server cần đẩy cập nhật thường xuyên hoặc trao đổi hai chiều với browser. Connection sống lâu khiến service phải quản lý heartbeat, queue và cleanup chứ không chỉ gửi được một message. Nếu cập nhật thưa và không cần trao đổi hai chiều, polling có thể giảm số phần phải vận hành; nếu vẫn chọn WebSocket, chính sách cho client chậm cần được quy định rõ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func (h *Hub) Publish(message string) int` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Publish phải dùng queue hữu hạn và không chờ client đọc mới kết thúc lời gọi. Client chậm cần bị ngắt đúng một lần, client nhanh nhận đủ messages, còn các lời gọi đồng thời không được gây race hoặc gửi vào channel đã đóng.
2. **Giải thích:** Sticky session có làm notification từ mọi backend tới được mọi browser không? Cần thêm gì khi có nhiều replica? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Nhiều goroutine broadcaster gọi `conn.WriteMessage` trên cùng connection. Khi tải cao, chương trình panic do ghi đồng thời. Ai nên là nơi duy nhất ghi connection, và các broadcaster gửi dữ liệu tới nơi đó thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

Hàm cần viết: `func (h *Hub) Publish(message string) int`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** Sticky sessions có làm notification từ mọi backend tới mọi browser không?

Sticky session không tự phát event tới mọi browser, vì nó chỉ quyết định browser giữ connection với replica nào. Nếu một event sinh ở replica khác, nó vẫn cần broker hoặc cơ chế fan-out để tới replica có subscriber. Nếu không có đường chuyển đó, browser có thể không nhận notification dù kết nối của nó hoàn toàn khỏe.

Cũng cần quy định reconnect lấy lại trạng thái ra sao và mỗi connection được phép nghe topic nào. Test nên dùng ít nhất hai replica, để browser nối một bên rồi phát event từ bên kia. Hub trong bộ nhớ chỉ kiểm tra queue và vòng đời client trong một process, chưa chứng minh việc phân phối giữa replica.

### Đáp án bài tập 3 — Đoán kết quả

```text
0 1
```

Lần đầu queue còn một chỗ nên không ngắt ai, trả 0. Chưa có người đọc nên lần hai queue đầy; hub đóng và xóa client chậm, trả 1.

### Đáp án bài tập 4 — Tìm lỗi

Chỉ một write pump được ghi lên mỗi WebSocket connection. Các goroutine khác đưa message vào queue có giới hạn. Test nhiều goroutine publish cùng lúc, kiểm tra không ghi đồng thời trên connection và không để client chậm chặn cả hub.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session076

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
