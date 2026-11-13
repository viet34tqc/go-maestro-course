# Session 074 — Bài tập: HTTP–gRPC transcoding và API contracts

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Bind(rawPath, rawQuery string) (Request,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Bind cần đọc đúng device segment, nhận limit hợp lệ và dùng mặc định 10 khi query không gửi limit. Path sai, slash đã encode, query lặp hoặc lạ và limit ngoài 1 đến 100 đều phải bị từ chối.
2. **Giải thích:** Sau khi đổi protobuf service package, gRPC trực tiếp vẫn gọi được nhưng HTTP trả 404. Bạn kiểm tra những gì? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Transcoder đã bật, nhưng route chỉ khớp `/v1/devices/`. gRPC trực tiếp chạy được còn HTTP 404. Sau filter, router nhìn thấy đường dẫn nào? Cấu hình route cần được kiểm tra thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"fmt"
	"net/url"
	"strconv"
)

type Request struct {
	Device string
	Limit  int
}

func Bind(rawPath, rawQuery string) (Request, error) { panic("exercise not implemented") }
func main()                                          { r, _ := Bind("/v1/devices/cpe-1", "limit=20"); fmt.Println(r.Device, r.Limit) }

var (
	_ = fmt.Sprint
	_ = url.Parse
	_ = strconv.Atoi
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
