# Session 072 — Bài tập: Protobuf, presence và protojson

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodePatch(data []byte) (Patch, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. DecodePatch phải giữ Limit=nil khi request là {}, nhưng tạo pointer khác nil khi client gửi rõ limit=0. Số âm hoặc JSON sai cú pháp phải trả lỗi; bài này chỉ là mô hình presence bằng JSON, không phải parser protobuf.
2. **Giải thích:** Client gửi limit=0 để xóa giới hạn. Vì sao chỉ kiểm tra `GetLimit()==0` chưa đủ để biết yêu cầu này? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Handler dùng `encoding/json.Marshal(generatedDevice)`. Frontend nhận revision int64 và Timestamp khác dạng ProtoJSON đã thống nhất. Cần đổi serializer nào và test những trường hợp gì? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Limit *int `json:"limit,omitempty"`
}

func DecodePatch(data []byte) (Patch, error) { panic("exercise not implemented") }
func main()                                  { p, _ := DecodePatch([]byte(`{"limit":0}`)); fmt.Println(p.Limit != nil, *p.Limit) }

var (
	_ = json.Valid
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
