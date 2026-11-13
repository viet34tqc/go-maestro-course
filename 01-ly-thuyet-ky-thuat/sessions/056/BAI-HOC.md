# Session 056 — Server-side sessions và refresh coordination

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết SaveRotation để một lần ghi từ session version cũ không thay token mới đã được lưu. Sau bài này, bạn cũng có thể giải thích điều CAS bảo vệ được và điều nó không sửa được khi hai pod đã cùng gọi refresh ra IdP.

## 2. Fundamental concepts

Browser thường chỉ nên giữ một mã session khó đoán, còn backend giữ access token và refresh token. Khi access token sắp hết hạn, hai request tới hai pod có thể cùng muốn refresh. Với refresh token được đổi sau mỗi lần dùng, hai cuộc gọi cùng dùng token cũ có thể làm phiên đăng nhập hỏng. Vì thế cần điều phối cả lúc đọc session, gọi IdP và lưu token mới, chứ không chỉ khóa riêng một lệnh ghi.

Lab tập trung vào compare-and-swap, hay CAS: chỉ lưu nếu version hiện tại vẫn bằng version mà người ghi đã đọc. Ví dụ A và B cùng đọc version 3, B lưu trước thành version 4 thì A không được ghi đè bằng dữ liệu của version 3. CAS bảo vệ dữ liệu trong store, nhưng không thu hồi cuộc gọi refresh mà A đã gửi ra IdP. Nếu dùng lease, tức quyền giữ khóa có thời hạn, chủ cũ vẫn có thể chạy tiếp sau khi quyền đó hết hạn.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Session là state phía server gắn với một mã mà browser giữ. Refresh là thay đổi shared state, nên nhiều request hoặc replicas cần phối hợp để không ghi đè token mới bằng kết quả cũ.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	version := 3
	expectedA, expectedB := version, version
	save := func(expected int) bool {
		if expected != version {
			return false
		}
		version++
		return true
	}
	fmt.Println(save(expectedB), save(expectedA), version)
}

// Output:
// true false 4
```

Chương trình cho B lưu trước nên lần lưu đầu trả true và version tăng lên 4. Lần của A trả false vì expected vẫn là 3, nhờ vậy token mới không bị thay bằng token cũ. Trong hệ thống nhiều pod, release lease phải so owner trong thao tác nguyên tử để A không xóa khóa B vừa lấy. Muốn ngăn ghi muộn còn cần version hoặc fencing được kiểm tra tại nơi nhận write; lease không tạo ra bảo đảm chỉ gọi IdP đúng một lần.

## 5. Why & Trade-offs

Session ở backend phù hợp khi ứng dụng không muốn đưa token tới JavaScript và cần chủ động quản lý refresh hoặc logout. Sự thuận tiện đó đi cùng việc phải giới hạn tuổi session, xử lý store lỗi và điều phối nhiều pod cùng refresh. Vì lease có thể hết hạn trong khi chủ cũ chưa dừng, thiết kế cần tính cả ghi muộn và kết quả IdP chưa rõ chứ không chỉ kiểm tra khóa đã được lấy thành công.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
