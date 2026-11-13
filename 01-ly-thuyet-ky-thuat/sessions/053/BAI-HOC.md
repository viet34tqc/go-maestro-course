# Session 053 — Functional core, imperative shell và legacy semantics

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ tách quyết định PATCH khỏi việc đọc và lưu dữ liệu mà vẫn giữ hành vi endpoint cũ. Qua ApplyLegacy, bạn cần phân biệt kiểm tra một quy tắc thuần với kiểm tra việc ghi đồng thời ở storage.

## 2. Fundamental concepts

Khi refactor một handler cũ, phần khó thường là giữ những quy tắc nhỏ mà client đang dựa vào. Chẳng hạn PATCH thiếu limit có thể nghĩa là giữ nguyên, còn gửi limit=0 mới nghĩa là bỏ giới hạn. Functional core là phần tính quyết định từ input mà không gọi mạng, database hay đồng hồ. Imperative shell là phần thu thập dữ liệu, gọi core rồi thực hiện việc ghi hoặc những tác dụng phụ cần thiết.

Lab tách quy tắc PATCH để có thể kiểm tra trực tiếp: missing giữ current, null xóa về 0, explicit zero cũng cập nhật thành 0 và số âm bị từ chối. Đây là cách hiểu của bài, không phải quy tắc mặc định cho mọi API. Nếu bỏ thông tin field có mặt rồi biến cả missing và zero thành 0, refactor đã đổi hành vi của client. Những test ghi lại hành vi đang có giúp phát hiện thay đổi đó trước khi thay implementation.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Functional core nhận dữ liệu và tính kết quả; imperative shell thực hiện IO và quản lý lifecycle. Hãy tách quyết định có thể test bằng input/output khỏi thao tác phải tương tác với thế giới bên ngoài.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	current := 10
	apply := func(present, null bool, value int) int {
		if !present {
			return current
		}
		if null {
			return 0
		}
		return value
	}
	fmt.Println(apply(false, false, 0))
	fmt.Println(apply(true, true, 0))
	fmt.Println(apply(true, false, 0))
}

// Output:
// 10
// 0
// 0
```

Chương trình bắt đầu từ current=10 và in 10 cho missing, nhưng in 0 cho cả null lẫn explicit zero. Dù hai trường hợp cuối ra cùng số, thông tin input vẫn cần giữ để core áp dụng đúng quy tắc. Shell có thể bỏ save khi giá trị không đổi và giữ lỗi store để phía trên nhận diện được. Tuy nhiên, đọc current rồi save vẫn có thể ghi đè thay đổi của caller khác; pure function không thay transaction hoặc kiểm tra version tại database.

## 5. Why & Trade-offs

Tách core khỏi I/O giúp refactor những handler có nhiều quyết định nhỏ mà không phải dựng mọi dependency để kiểm tra từng nhánh. Lợi ích này cần đi cùng test ghi lại hành vi cũ, vì code gọn hơn nhưng đổi missing thành zero vẫn làm client bị ảnh hưởng. Những bảo đảm về ghi đồng thời và độ bền dữ liệu vẫn thuộc shell cùng storage, nên cần kiểm tra riêng thay vì suy ra từ test pure function.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/doc/effective_go#errors).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
