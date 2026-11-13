# Session 043 — PostgreSQL, SQL và database/sql

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md); [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `TenantQuery` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Trong hệ thống có nhiều khách hàng, một truy vấn đúng cú pháp vẫn có thể sai nghiêm trọng nếu đọc nhầm dữ liệu tenant khác. Tenant là phạm vi khách hàng mà request được phép xử lý. SQL cần giữ điều kiện tenant đồng thời truyền dữ liệu người dùng qua tham số, thay vì ghép chúng vào câu lệnh.

Với PostgreSQL, $1, $2 và $3 là chỗ dành cho các giá trị driver sẽ truyền riêng. Ví dụ đầu cố ý dùng tenant trông giống một đoạn SQL để cho thấy sự tách biệt giữa câu lệnh và dữ liệu.

## 3. Mental model

SQL text mô tả thao tác, còn args chứa dữ liệu của request. Tenant condition giới hạn phạm vi đọc; cursor và ORDER BY cùng xác định cách trang sau tiếp nối trang trước.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	query := "SELECT id FROM devices WHERE tenant_id = $1 AND id > $2 ORDER BY id LIMIT $3"
	args := []any{"a' OR true --", int64(0), 2}
	fmt.Println(strings.Contains(query, "OR true"))
	fmt.Println(args[0])
}

// Output:
// false
// a' OR true --
```

Biến query chỉ chứa các placeholder cùng điều kiện đã định sẵn. Chuỗi a' OR true -- nằm trong args[0], nên strings.Contains không tìm thấy OR true trong query và in false. Dòng tiếp theo in nguyên tenant, cho thấy việc dùng tham số không cần sửa hoặc xóa nội dung đầu vào để tránh nối thành SQL.

Phân trang của bài dùng id > after và ORDER BY id, vì trang sau cần bắt đầu sau mốc đã đọc. Limit giới hạn số dòng mỗi trang; after phải không âm. Hàm builder chỉ tạo query và args, còn driver cùng DB thật mới thực thi việc đọc.

Ví dụ thứ hai: Với trang trước kết thúc ở id 10, trang sau đặt after=10 để tiếp tục lấy các id lớn hơn theo thứ tự. Khi mở rộng truy vấn có JOIN, cần ghép theo cả tenant_id và ID: chỉ lọc tenant ở bảng chính vẫn có thể nối với dòng cùng ID thuộc tenant khác. Tham số SQL chỉ đại diện cho giá trị; tên cột hoặc hướng sort do người dùng chọn cần được kiểm tra qua danh sách cho phép.

## 5. Why & Trade-offs

Builder chỉ bảo vệ câu SQL và thứ tự tham số, không xác nhận planner, pool hay lỗi đọc dữ liệu. Khi chạy QueryContext, đặt defer rows.Close sau khi truy vấn thành công và kiểm tra rows.Err sau vòng Next. Với JOIN, giữ điều kiện tenant ở cả quan hệ ghép cần thiết để tránh lấy dòng cùng ID của tenant khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/doc/database/querying)
- [Tài liệu chính thức 2](https://go.dev/doc/database/execute-transactions)
- [Tài liệu chính thức 3](https://go.dev/doc/database/manage-connections)
- [Tài liệu chính thức 4](https://www.postgresql.org/docs/current/indexes-multicolumn.html)
