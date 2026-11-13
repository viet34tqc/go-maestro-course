# Session 035 — Resource ownership và graceful shutdown

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 030](../030/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Stop` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi service dừng, công việc đang chạy có thể vẫn cần kết nối hoặc tệp đang mở. Graceful shutdown là cách ngừng nhận việc mới, chờ phần việc cũ hoàn tất rồi mới giải phóng tài nguyên. Nếu đóng tài nguyên quá sớm, công việc cũ có thể lỗi giữa chừng.

Ví dụ đầu tập trung vào cleanup, tức bước đóng tài nguyên sau khi làm việc. Dùng defer giúp đặt trách nhiệm này ở một nơi, thay vì phải nhớ gọi nó trước từng return.

## 3. Mental model

Shutdown là một quy trình: ngừng nhận việc mới, chờ việc đã nhận, rồi đóng dependencies. Đóng database trước khi handlers xong có thể biến một lần deploy bình thường thành hàng loạt request lỗi.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func stop(work func() error, closeResource func()) error {
	defer closeResource()
	return work()
}
func main() {
	err := stop(func() error { return nil }, func() { fmt.Println("closed") })
	fmt.Println(err)
}

// Output:
// closed
// <nil>
```

Hàm stop nhận hai hàm: work làm công việc chính, còn closeResource đóng tài nguyên. Câu lệnh defer đăng ký bước đóng ngay khi stop bắt đầu, nhưng chỉ chạy khi stop chuẩn bị trả về. Vì thế main thấy dòng closed trước khi in giá trị lỗi nil.

Nếu work trả lỗi thì defer vẫn chạy, nên không bỏ quên tài nguyên trên đường lỗi. Lab Stop mở rộng ví dụ này: cleanup cũng có thể trả lỗi, và hàm phải giữ được cả lỗi công việc lẫn lỗi cleanup cho bên gọi.

Ví dụ thứ hai: Khi ctx đã hủy trước lúc Stop bắt đầu, drain không được gọi vì công việc không còn ngân sách chờ. Cleanup vẫn chạy để đóng tài nguyên. Nếu cả drain lẫn cleanup đều lỗi, errors.Join giữ cả hai nguyên nhân để bên gọi kiểm tra từng lỗi bằng errors.Is.

## 5. Why & Trade-offs

Context không thể ép một hàm bất kỳ dừng lại, nên drain phải tự dùng tín hiệu hủy hoặc API có hỗ trợ context. Stop chỉ có thể chờ drain kết thúc rồi cleanup theo đúng thứ tự. Nếu thư viện không hỗ trợ hủy, cần cơ chế dừng riêng của nó; tạo thêm goroutine rồi bỏ đi không giải quyết được trách nhiệm đóng tài nguyên.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/net/http#Server.Shutdown)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
