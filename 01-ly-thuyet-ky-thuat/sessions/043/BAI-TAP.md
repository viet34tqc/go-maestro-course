# Session 043 — Bài tập: PostgreSQL, SQL và database/sql

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func TenantQuery(tenant string, after int64, limit int) (string, []any, error)
```

Hãy giữ các hành vi sau khi triển khai:

- TenantQuery chỉ tạo SQL, không thực thi PostgreSQL. Tenant không được chỉ có khoảng trắng, after không âm và limit phải từ 1 đến 100.
- Câu SQL cần dùng $1/$2/$3, có điều kiện tenant, điều kiện cursor và ORDER BY. Args phải giữ nguyên tenant, sau đó là after kiểu int64 và limit kiểu int.
- Phần tích hợp database ở gốc khóa học mới chạy truy vấn trên DB thật; test builder không thay thế phần đó.


### Bài tập 2 — Giải thích

Nếu chỉ kiểm tra Scan trong vòng rows.Next, không xét Rows.Err và không đóng rows, lỗi nào bị bỏ sót và pool kết nối bị ảnh hưởng thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../043/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
q, args, err := TenantQuery("a' OR true --", 0, 2)
fmt.Println(strings.Contains(q, "OR true"), args[0], err)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
rows, err := db.QueryContext(ctx, query, tenant)
if err != nil {
	return nil, err
}
for rows.Next() {
	if err := rows.Scan(&id); err != nil {
		return nil, err
	}
}
return ids, nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	panic("exercise not implemented")
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
