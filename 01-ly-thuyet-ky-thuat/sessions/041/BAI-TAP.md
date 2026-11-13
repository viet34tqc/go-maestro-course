# Session 041 — Bài tập: Modules, workspaces và code generation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func BuildPlan(goWork, localReplace string) (Plan, error)
```

Hãy giữ các hành vi sau khi triển khai:

- BuildPlan chỉ nhận goWork rỗng hoặc off rồi chuẩn hóa về off. Đường dẫn workspace cụ thể và localReplace khác rỗng đều phải trả lỗi.
- Plan hợp lệ phải có ba command verify, vet, test đúng thứ tự và đúng nội dung mà test yêu cầu.
- Hàm chỉ tạo dữ liệu kế hoạch, không phân tích go.mod, chạy shell hoặc sửa file.


### Bài tập 2 — Giải thích

Máy cá nhân build được nhờ go.work dùng ../shared, nhưng CI chạy GOWORK=off lại lỗi import: vì sao? go.sum có cố định toàn bộ phiên bản đã chọn không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../041/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
p, err := BuildPlan("/tmp/dev.work", "")
fmt.Println(p.Work == "", len(p.Commands), err != nil)
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```sh
# Local shell
GOWORK=/tmp/dev.work go test ./...
# CI shell, cùng module checkout
GOWORK=off go test ./...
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

type Plan struct {
	Work     string
	Commands []string
}

func BuildPlan(goWork, localReplace string) (Plan, error) {
	panic("exercise not implemented")
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
