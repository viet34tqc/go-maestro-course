# Session 045 — Write idempotency, concurrency và outbox

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md); [Session 033](../033/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Apply` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Client có thể gửi lại cùng yêu cầu khi chưa nhận được phản hồi, dù server đã ghi dữ liệu thành công. Idempotency là cách để lần gửi lại ấy trả kết quả đã có mà không tạo thêm thay đổi. Key chống trùng cần gắn với tenant để yêu cầu của hai khách hàng không bị coi là một.

Ví dụ đầu chỉ lưu kết quả theo key trong map để làm rõ ý tưởng. Lab sẽ bổ sung kiểm tra nội dung, phiên bản và đồng bộ; lưu trong bộ nhớ vẫn chưa có tính bền vững khi tiến trình dừng.

## 3. Mental model

Một request retry có thể đại diện cho cùng một ý định ghi. Idempotency record giúp nhận lại ý định ấy; transaction phải giữ kết quả, thay đổi dữ liệu và outbox nhất quán theo contract đã chọn.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	seen := map[string]int{}
	version := 0
	apply := func(key string) int {
		if old, ok := seen[key]; ok {
			return old
		}
		version++
		seen[key] = version
		return version
	}
	fmt.Println(apply("a:key1"), apply("a:key1"))
	fmt.Println(version)
}

// Output:
// 1 1
// 1
```

Hàm apply kiểm tra seen trước khi tăng version. Lần đầu với a:key1 chưa có kết quả nên version tăng thành 1 và được lưu lại. Lần thứ hai tìm thấy kết quả cũ, trả 1 ngay và không tăng version, vì vậy cả hai kết quả cùng là 1 và version cuối vẫn bằng 1.

Thứ tự tra key cũ trước khi kiểm tra trạng thái hiện tại rất quan trọng. Trong lab, dữ liệu có thể đã được cập nhật tiếp sau lần ghi đầu; một replay hợp lệ vẫn phải nhận Result gốc của nó. Nếu kiểm tra expected version trước, replay có thể bị báo xung đột sai chỉ vì đã có yêu cầu khác ghi sau đó.

Optimistic version là cách chỉ chấp nhận ghi khi phiên bản hiện tại khớp phiên bản Expected mà yêu cầu gửi kèm.

Ví dụ thứ hai: Cùng key mà Payload hoặc Expected khác là xung đột, không phải replay hợp lệ. Outbox là nơi ghi sự kiện cùng giao dịch với state; publisher gửi sự kiện tới broker và consumer nhận để xử lý. Nếu publisher phải gửi lại sau sự cố, consumer vẫn cần chống trùng, còn dữ liệu chống trùng phải được giữ đủ lâu cho khoảng thời gian client có thể retry.

## 5. Why & Trade-offs

Mutex làm các bước trong Store không xen vào nhau giữa goroutine, nhưng không giữ dữ liệu khi tiến trình dừng và không bảo vệ nhiều bản sao service. Muốn chống trùng bền vững cần DB transaction, ràng buộc duy nhất và outbox phù hợp. Publisher có thể gửi lại sau sự cố, nên consumer vẫn phải tránh xử lý trùng sự kiện.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://www.postgresql.org/docs/current/transaction-iso.html)
- [Tài liệu chính thức 2](https://www.postgresql.org/docs/current/sql-insert.html)
- [Tài liệu chính thức 3](https://go.dev/doc/database/execute-transactions)
