# Session 053 — Bài tập: Functional core, imperative shell và legacy semantics

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ApplyLegacy(current int, p Patch) (int, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ApplyLegacy cần giữ current khi thiếu field, nhận null hoặc explicit zero như cập nhật thành 0 và từ chối số âm. Shell không được save khi kết quả không đổi và phải giữ chuỗi lỗi store để caller còn nhận diện nguyên nhân.
2. **Giải thích:** Refactor đổi missing thành zero vì cả hai có zero value trong Go. Vì sao đây không còn là refactor? Shell read-then-save có race nào? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Patch struct {
	Present, Null bool
	Value         int
}

// ApplyLegacy encodes an explicit migration contract: missing keeps, null clears.
func ApplyLegacy(current int, p Patch) (int, error) {
	panic("exercise not implemented")
}

type Save func(int) error

func Update(current int, p Patch, save Save) error {
	next, err := ApplyLegacy(current, p)
	if err != nil {
		return err
	}
	if next == current {
		return nil
	}
	return save(next)
}

func main() { n, err := ApplyLegacy(7, Patch{Present: true, Value: 0}); fmt.Println(n, err) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
