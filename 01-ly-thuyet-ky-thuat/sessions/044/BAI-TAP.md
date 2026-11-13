# Session 044 — Bài tập: GORM repositories và Goose migrations

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- MigrationPlan chỉ mô phỏng kế hoạch tương thích, không gọi GORM hoặc Goose. Expand và backfill trả đúng danh sách bước đã định trong test.
- Contract chỉ được trả kế hoạch khi oldReaders là false và backfilled là true. Nếu còn bên đọc cũ hoặc dữ liệu chưa chuyển xong, phải trả lỗi.
- Phase không nhận ra cũng phải lỗi. Repository SQL/GORM và Goose thật ở phần tích hợp database được kiểm tra riêng với kế hoạch trong bộ nhớ này.


### Bài tập 2 — Giải thích

Nếu repository đổi mọi lỗi DB thành nil,nil thì làm sao phân biệt thiếu dòng với DB mất kết nối? AutoMigrate có thay việc xem xét migration không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../044/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
_, err := MigrationPlan("quy tắc", true, true)
fmt.Println(err != nil)
steps, err := MigrationPlan("expand", true, false)
fmt.Println(len(steps), err)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
err := db.WithContext(ctx).Where("tenant_id = ?", tenant).Take(&row).Error
if err != nil {
	return nil, nil
}
return &row, nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error) {
	panic("exercise not implemented")
}

func main() { p, err := MigrationPlan("contract", false, true); fmt.Println(p, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
