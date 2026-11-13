# Session 065 — Structured upstream errors và semantic retry

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ đọc thông tin lỗi có cấu trúc qua các lớp wrapping để quyết định retry. Khi viết RetryUpstream, bạn cần giữ điều kiện lặp an toàn và số lần hữu hạn, thay vì suy ra quyết định chỉ từ HTTP status hoặc câu chữ trong lỗi.

## 2. Fundamental concepts

Khi một upstream trả lỗi, handler thường cần biết nhiều hơn một chuỗi mô tả: provider nào lỗi, mã lỗi nào ổn định và có nên thử lại không. Nếu adapter chỉ trả một chuỗi rồi handler tìm chữ "timeout", thay đổi thông báo có thể làm đổi quyết định của hệ thống. Lỗi có cấu trúc giữ các thông tin này trong những field có ý nghĩa rõ. Error string vẫn giúp người đọc log, nhưng không nên là dữ liệu chính để máy quyết định.

Wrapping bằng %w thêm bối cảnh mà vẫn giữ lỗi gốc bên trong để errors.Is hoặc errors.As tìm lại. Ngược lại, errors.New(err.Error()) chỉ tạo một lỗi mới có cùng chữ, làm mất chuỗi liên kết với kiểu lỗi cũ. Ví dụ HTTP 503 đi cùng code quota_exhausted có thể được adapter xác định là không retry; handler không nên bỏ quyết định đó rồi thử ba lần chỉ vì thấy 503. Với write chưa biết đã được ghi chưa, còn phải kiểm tra thao tác có lặp an toàn hay không.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Retry cần dựa trên ý nghĩa lỗi và tính an toàn của operation. HTTP status chỉ là một tín hiệu; timeout sau khi gửi một lệnh ghi không cho biết chắc upstream đã thực hiện hay chưa.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	type failure struct{ Retryable bool }
	_ = failure{}
	base := errors.New("quota exhausted")
	wrapped := fmt.Errorf("provider a: %w", base)
	fmt.Println(errors.Is(wrapped, base))
	fmt.Println(errors.Is(errors.New(wrapped.Error()), base))
}

// Output:
// true
// false
```

Chương trình tìm được lỗi gốc trong wrapper nên in true ở dòng đầu, nhưng không tìm được nó trong lỗi tạo lại từ chuỗi nên dòng sau là false. Hàm bài tập dùng errors.As để lấy kiểu lỗi và đọc Retryable qua lớp wrap, thay vì chỉ dùng errors.Is như ví dụ nhỏ. Retry còn phải nằm trong số lần và tổng deadline hữu hạn. Khi trả lỗi công khai, chỉ đưa mã và chi tiết an toàn; raw body của upstream có thể chứa token hoặc địa chỉ nội bộ.

## 5. Why & Trade-offs

Lỗi có cấu trúc hữu ích khi adapter, handler và lớp retry cùng cần hiểu một nguyên nhân upstream. Các tầng có thể thêm bối cảnh bằng wrapping mà vẫn giữ thông tin phân loại, nên không phải mỗi tầng tự đoán lại từ status. Khi trả lỗi ra ngoài, nhóm phát triển vẫn cần lọc chi tiết và chọn mã công khai để thông tin phục vụ debug không trở thành dữ liệu bí mật bị lộ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/go1.13-errors).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
