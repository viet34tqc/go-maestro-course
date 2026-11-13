# Session 058 — Resilience và failure budgets

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ quyết định một lỗi có được thử lại dựa trên khả năng lặp an toàn của thao tác và số lần còn cho phép. Bạn cũng cần giải thích vì sao POST timeout không chứng minh upstream chưa thực hiện tác vụ.

## 2. Fundamental concepts

Bạn gửi POST tạo tác vụ provisioning, nhưng sau khi server nhận body thì đường mạng mất và client hết thời gian chờ. Client biết mình chưa nhận được response, nhưng chưa biết server đã tạo tác vụ hay chưa. Timeout chỉ giới hạn thời gian đợi, không xác nhận thao tác chưa xảy ra. Retry trong tình huống này có thể tạo tác vụ lần hai nếu server không có cách nhận ra hai request là cùng một yêu cầu.

Idempotency là khả năng lặp thao tác mà không tạo thêm tác dụng ngoài ý định đã định nghĩa. GET thường phù hợp để thử lại khi lỗi tạm thời, còn POST cần quy tắc riêng như idempotency key được server thực sự dùng để khử trùng. Một header tự đặt không đủ tạo ra bảo đảm đó. Mỗi lần thử còn phải nằm trong tổng deadline và số lần cho phép, để retry không kéo dài vô hạn hoặc làm upstream đang lỗi nhận thêm tải.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Mỗi retry tiêu thêm một phần ngân sách thời gian và capacity. Hãy tính từ deadline của caller ngược về từng attempt; lỗi kéo dài thường cần giảm áp lực thay vì tăng số lần gọi.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	retry := func(method string, enforcedKey bool, attempt int) bool {
		if attempt >= 3 {
			return false
		}
		return method == "GET" || enforcedKey
	}
	fmt.Println(retry("POST", false, 1))
	fmt.Println(retry("POST", true, 1))
	fmt.Println(retry("GET", false, 3))
}

// Output:
// false
// true
// false
```

Chương trình từ chối POST không có key được thực thi, nhưng cho phép POST khi đã giả định server khử trùng bằng key. GET ở lần thứ ba vẫn bị chặn vì đã hết số lần cho phép, cho thấy thao tác an toàn cũng không được retry vô hạn. Circuit breaker là cơ chế tạm ngừng gọi nơi đang lỗi, rồi cho ít cuộc gọi thử để xem đã hồi phục chưa. Nó bổ sung cho timeout và retry, chứ không thay thế việc xác định write có lặp an toàn hay không.

## 5. Why & Trade-offs

Timeout, retry và circuit breaker hữu ích khi upstream có thể chậm hoặc lỗi tạm thời, nhưng chúng phục vụ những mục tiêu khác nhau. Retry chỉ có ích khi thao tác lặp an toàn và nơi nhận còn khả năng xử lý; nếu không, nó có thể làm tăng tải hoặc lặp tác dụng phụ. Vì vậy người thiết kế cần chọn tổng thời gian, số lần thử và cách xử lý kết quả chưa xác định theo API cụ thể.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
