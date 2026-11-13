# Session 070 — Bài tập: Self-registration, descriptors và contracts

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Kết quả cần đặt mỗi dependency trước file dùng nó, chỉ chứa mỗi file một lần và có thứ tự ổn định với cùng input. Nếu thiếu dependency hoặc gặp vòng lặp, DescriptorOrder phải trả lỗi thay vì trả một danh sách đọc dở.
2. **Giải thích:** Backend đã bỏ service cũ nhưng persisted registry còn entry. Tại sao không xóa mọi entry có cùng proto service khi startup? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
	"sort"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sort.Strings
)

type Descriptor struct {
	Name    string
	Imports []string
}

// DescriptorOrder models dependency closure, not protobuf parsing.
func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := DescriptorOrder("api", map[string]Descriptor{"api": {Imports: []string{"base"}}, "base": {}})
	fmt.Println(v, err)
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
