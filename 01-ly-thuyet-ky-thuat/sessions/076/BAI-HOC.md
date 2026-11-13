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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional