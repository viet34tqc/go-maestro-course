# Session 029 — Bài tập: Typed configuration và startup validation

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Load(env map[string]string) (Config, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Khi map env là nil hoặc thiếu các key cấu hình, dùng Port 8080 và Timeout 2s. Không được sửa map của bên gọi trong quá trình đọc.
- Nếu PORT đã tồn tại, chuỗi phải đọc được thành số trong khoảng 1..65535. Chuỗi rỗng không được xem như key chưa khai báo.
- Nếu TIMEOUT đã tồn tại, chuỗi phải đọc được bằng time.ParseDuration và cho thời gian dương. Giá trị rỗng, sai đơn vị hoặc không dương đều phải trả lỗi.


### Bài tập 2 — Giải thích

PORT đã khai báo nhưng rỗng có nên dùng mặc định không? Nếu cấu hình có password, ghi log thế nào cho an toàn?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../029/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
port, _ := strconv.Atoi(env["PORT"])
return Config{Port: port}, nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
}

func Load(env map[string]string) (Config, error) { panic("exercise not implemented") }
func main()                                      { cfg, err := Load(map[string]string{"PORT": "9005"}); fmt.Println(cfg, err) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
