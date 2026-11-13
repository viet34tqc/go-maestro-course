# Session 075 — Bài tập: Async jobs, action tracking và polling

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Advance(current State, next State, result Result) (State,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Advance chỉ được nhận queued tới running và running tới trạng thái cuối, không cho trạng thái cuối quay lại. Counts không được âm và partial phải có cả thành công lẫn lỗi; nếu update sai, hàm trả trạng thái cũ cùng lỗi.
2. **Giải thích:** Worker crash sau khi upstream nhận lệnh reboot nhưng trước khi lưu succeeded. Thử lại có an toàn không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Job đã succeeded nhưng callback muộn ghi thẳng `state=running`, khiến UI lại hiện đang chạy. Cần kiểm tra chuyển trạng thái và version ở đâu trước khi ghi? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Partial   State = "partial"
)

type Result struct{ Succeeded, Failed int }

func Advance(current State, next State, result Result) (State, error) {
	panic("exercise not implemented")
}
func main() { s, _ := Advance(Running, Partial, Result{2, 1}); fmt.Println(s) }

var (
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
