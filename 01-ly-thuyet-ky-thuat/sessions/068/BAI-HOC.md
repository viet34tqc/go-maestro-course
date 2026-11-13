# Session 068 — Realtime connection lifecycle

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết Forward để pump giữ thứ tự event và thoát được khi người nhận ngừng đọc. Bạn cần xác định phía nào đóng từng channel và vì sao hủy context phải được kiểm tra cả ở bước gửi.

## 2. Fundamental concepts

Một kết nối realtime thường có goroutine nhận event từ phía backend rồi chuyển tới browser. Nếu browser ngừng đọc, goroutine có thể kẹt ở lệnh gửi dù toàn bộ request đã bị hủy. Pump là vòng lặp trung chuyển dữ liệu đó, và vòng đời của nó phải gắn với việc mở, sử dụng rồi đóng kết nối. Chỉ kiểm tra context trước khi nhận input chưa đủ, vì nó còn có thể bị kẹt ở bước gửi output.

Hàm Forward dùng select ở cả lúc chờ input lẫn lúc gửi output để luôn có đường thoát qua ctx.Done. Producer là phía gửi vào input nên chịu trách nhiệm đóng input khi hết dữ liệu, còn Forward đóng output sau khi nó ngừng gửi. Receiver không tự đóng channel còn có sender đang hoạt động, vì sender có thể panic khi gửi vào channel đã đóng. Khi tích hợp connection thật, còn cần đóng tài nguyên và đợi các pump thoát thay vì chỉ gọi cancel rồi bỏ đi.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Realtime connection là một state machine có kết nối, mất kết nối và nối lại. Subscription, timer và callbacks phải gắn với đúng lần kết nối để callback cũ không sửa state của lần mới.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan string)
	cancel()
	select {
	case out <- "event":
		fmt.Println("sent")
	case <-ctx.Done():
		fmt.Println("stopped")
	}
}

// Output:
// stopped
```

Chương trình tạo output không có người nhận, nhưng đã hủy context trước khi thử gửi nên nhánh stopped được chọn. Kết quả này cho thấy cancel có thể giải phóng một lệnh gửi đang chờ, không có nghĩa channel tự cung cấp mọi tính năng realtime. Thứ tự event trong process chưa bảo đảm browser nhận lại đủ dữ liệu sau reconnect. WebSocket framing, heartbeat, lưu event và resume cần protocol và kiểm tra riêng.

## 5. Why & Trade-offs

Pump có đường hủy ở cả bước nhận lẫn bước gửi phù hợp với stream sống lâu và client có thể rời đi bất kỳ lúc nào. Khi connection đóng, service cần biết các pump đã thoát trước khi dọn tài nguyên mà chúng còn dùng. Nếu sản phẩm cần nhận lại event sau reconnect, phải thiết kế thêm cách lưu và đánh dấu vị trí đã nhận; một channel có thứ tự trong process chưa đáp ứng yêu cầu đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/pipelines).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
