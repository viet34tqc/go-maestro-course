# Session 038 — Deterministic testing

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 034](../034/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Retry` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Retry là thử lại một thao tác sau khi nó thất bại. Để kiểm tra logic retry, test không cần chờ mạng thực sự lỗi: một hàm giả có thể chủ động trả lỗi ở lần đầu rồi thành công ở lần sau. Nhờ vậy số lần gọi và kết quả đều có thể dự đoán được.

Ví dụ đầu dùng biến calls để ghi lại lịch sử gọi. Nó giúp phân biệt “cuối cùng thành công” với “đã thử đúng số lần cần thiết”.

## 3. Mental model

Test tốt điều khiển nguyên nhân rồi quan sát kết quả. Dùng clock hoặc signal do test kiểm soát để biết công việc đã tới bước nào, thay vì chờ một khoảng thời gian rồi hy vọng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	temporary := errors.New("temporary")
	calls := 0
	fake := func() error {
		calls++
		if calls == 1 {
			return temporary
		}
		return nil
	}
	fmt.Println(errors.Is(fake(), temporary))
	fmt.Println(fake(), calls)
}

// Output:
// true
// <nil> 2
```

Hàm fake tăng calls mỗi khi được gọi. Ở lần đầu, nó trả đúng giá trị temporary nên errors.Is in true; ở lần thứ hai, nó trả nil và calls đã bằng 2. Hai dòng kết quả cho thấy ta điều khiển được cả nguyên nhân lỗi lẫn thời điểm thành công mà không dùng sleep.

Trong test của Retry, bạn có thể dùng cùng cách này để tạo lỗi vĩnh viễn, lỗi tạm thời kéo dài hoặc thành công ngay. Mỗi tình huống nên kiểm tra số lần gọi, không chỉ kiểm tra giá trị lỗi cuối.

Ví dụ thứ hai: Khi attempts bằng 3 và callback luôn trả ErrTemporary, test phải thấy đúng ba lần gọi. Nếu callback trả lỗi cố định không thuộc loại này, số lần gọi chỉ là một. Khi context đã hủy từ trước, callback không được chạy lần nào.

## 5. Why & Trade-offs

Hàm giả giúp kiểm tra retry mà không phụ thuộc tốc độ mạng hoặc lịch chạy của máy. Khi triển khai thực tế, backoff và giới hạn tổng thời gian còn cần được thiết kế riêng. Với thao tác ghi, phải biết lần thử lại có an toàn hay không; lỗi tạm thời hoặc timeout không chứng minh lần trước chưa ghi thành công.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/tutorial/add-a-test)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
