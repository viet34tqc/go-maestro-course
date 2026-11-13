# Session 044 — GORM repositories và Goose migrations

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 043](../043/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `MigrationPlan` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi triển khai nhiều bản ứng dụng nối tiếp nhau, có thể bản cũ và bản mới cùng đọc một schema. Nếu xóa cột ngay khi bản mới được deploy, bản cũ còn chạy sẽ lỗi. Vì vậy migration cần tính tới khả năng tương thích trong suốt thời gian chuyển đổi, không chỉ schema cuối cùng.

GORM là thư viện ánh xạ struct Go với DB; Goose quản lý migration theo phiên bản. Ví dụ đầu tách riêng điều kiện được phép bỏ phần schema cũ, để quan sát quy tắc mà chưa chạy các thư viện này.

## 3. Mental model

Schema migration là thay đổi trong lúc nhiều version ứng dụng có thể cùng hoạt động. Hãy hỏi cả code cũ lẫn code mới có đọc và ghi được schema ở từng bước không.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func canContract(oldReaders, backfilled bool) bool {
	return !oldReaders && backfilled
}
func main() {
	fmt.Println(canContract(true, true))
	fmt.Println(canContract(false, true))
}

// Output:
// false
// true
```

Hàm canContract chỉ trả true khi không còn oldReaders và backfilled đã hoàn tất. Lời gọi đầu vẫn còn bên đọc cũ nên in false dù dữ liệu đã chuyển xong. Lời gọi sau mới đủ cả hai điều kiện và in true.

Trong bài, expand là mở rộng schema bằng phần mới còn tương thích, backfill là điền dữ liệu lịch sử, còn contract là thu gọn phần cũ. MigrationPlan trả kế hoạch cho từng giai đoạn này. Nó không tự kiểm tra cluster còn bản cũ hay không; thông tin đó được bên gọi truyền vào.

Ví dụ thứ hai: Expand có thể thêm cột nullable và triển khai mã ghi cả cột cũ lẫn mới. Backfill điền dữ liệu lịch sử theo lô rồi xác nhận không còn dữ liệu thiếu. Chỉ sau khi không còn reader cũ mới đến contract để đặt NOT NULL và bỏ cột cũ.

## 5. Why & Trade-offs

Kế hoạch chuyển schema phải dựa trên cả dữ liệu lẫn các bản ứng dụng còn chạy. AutoMigrate không tự biết thời điểm an toàn để bỏ cột cũ, còn embed migration chỉ đóng gói tệp chứ không tự thực thi. Dùng test DB thật để xác minh migration và repository, thay vì suy ra từ test policy trong bộ nhớ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://gorm.io/docs/error_handling.html)
- [Tài liệu chính thức 2](https://gorm.io/docs/context.html)
- [Tài liệu chính thức 3](https://pressly.github.io/goose/documentation/provider/)
