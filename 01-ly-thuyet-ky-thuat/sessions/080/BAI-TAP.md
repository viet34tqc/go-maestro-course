# Session 080 — Bài tập: Envoy, xDS và rate limiting

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(p *Plane) Publish(next Snapshot) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Publish chỉ nhận version không rỗng và không trùng Active, đồng thời mọi route phải tham chiếu cluster có địa chỉ. Dependency sai phải giữ Active và ghi LastRejected, còn version sai không đổi LastRejected; khi nhận bản hợp lệ, hàm phải copy maps để caller sửa input không làm đổi Active.
2. **Giải thích:** Envoy gửi ACK có chứng minh API hoạt động thành công từ HTTP client tới upstream và trở về không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Builder xóa Active trước, rồi thêm route lần lượt. Gặp route thiếu cluster thì trả lỗi, nhưng cấu hình tốt đã mất. Cần kiểm tra và tạo bản mới theo thứ tự nào trước khi thay Active? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

type Snapshot struct {
	Version  string
	Clusters map[string]string
	Routes   map[string]string
}
type Plane struct {
	Active       Snapshot
	LastRejected string
}

func (p *Plane) Publish(next Snapshot) error { panic("exercise not implemented") }
func main() {
	p := &Plane{}
	_ = p.Publish(Snapshot{"v1", map[string]string{"rpc": "localhost:9000"}, map[string]string{"/": "rpc"}})
	fmt.Println(p.Active.Version)
}

var (
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
