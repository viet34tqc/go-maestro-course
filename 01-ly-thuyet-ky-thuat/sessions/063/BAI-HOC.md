# Session 063 — Caller và shared-work contexts

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Hiểu caller context và shared-work context. Tự viết `SharedFetch`, giải thích một trường hợp thành công và một trường hợp bị từ chối.

## 2. Fundamental concepts

Giả sử A là request đầu tiên cần một snapshot và B cũng muốn đợi cùng dữ liệu đó. A đóng browser trước khi fetch xong, nhưng B vẫn còn chờ. Context của A diễn tả việc A không còn quan tâm; nếu dùng thẳng nó cho công việc chung thì dữ liệu B cần cũng bị hủy theo. Vì vậy cần tách thời gian một caller được chờ khỏi thời gian fetch dùng tài nguyên.

Lab tạo work context bằng WithoutCancel rồi đặt WithTimeout riêng để giữ những giá trị context cần thiết mà không thừa kế việc caller hủy. Caller có thể trả về sớm, còn fetch vẫn có budget, tức khoảng thời gian tối đa được phép chạy, để hoàn tất. Channel kết quả có buffer giúp goroutine không kẹt lúc gửi nếu caller đã đi mất. Hàm này minh họa một read với hai vòng đời, chưa tự gom nhiều request thành một flight; muốn coalescing phải ghép thêm cơ chế như [C15](../062/BAI-HOC.md).

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Caller đang chờ và công việc dùng chung có thể có hai vòng đời khác nhau. Một caller rời đi không nhất thiết hủy việc mà caller khác còn cần; shared work vẫn phải có deadline và đường dừng riêng.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	caller, cancelCaller := context.WithCancel(context.Background())
	work, cancelWork := context.WithTimeout(context.WithoutCancel(caller), time.Minute)
	defer cancelWork()
	cancelCaller()
	_, hasDeadline := work.Deadline()
	fmt.Println(caller.Err() != nil, work.Err() == nil, hasDeadline)
}

// Output:
// true true true
```

Output cho biết caller đã bị hủy nhưng work chưa bị hủy và vẫn có deadline riêng. Không được hiểu kết quả này thành việc goroutine có thể chạy vô hạn: fetch phải truyền context tới thư viện I/O biết kiểm tra hủy và nên dừng theo shutdown của service. Cách tách này cũng không tự áp dụng cho write như đổi mật khẩu, vì thao tác có thể đã ghi dù caller không còn đợi. Write cần quy tắc hoàn tất và xác định kết quả riêng, không chỉ thay context.

## 5. Why & Trade-offs

Tách context phù hợp với một read dùng chung mà việc một người rời đi không nên làm hỏng kết quả người khác đang chờ. Vì fetch có thể tiếp tục sau caller, service phải đặt timeout riêng và có cách dừng nó khi service tắt, thay vì chỉ dùng Background rồi để tự chạy. Đối với write, nhóm phát triển cần quy định kết quả đã ghi và trách nhiệm hoàn tất trước khi quyết định công việc có được tiếp tục sau khi caller hủy hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/context#WithoutCancel).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
