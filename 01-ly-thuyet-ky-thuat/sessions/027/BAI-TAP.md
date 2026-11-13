# Session 027 — Bài tập: Package boundaries và import direction

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Label(raw string) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Khi nhận raw, hãy bỏ khoảng trắng đầu và cuối trước khi tạo tên trong domain. Nếu tên còn rỗng, Label phải trả chuỗi rỗng cùng lỗi.
- Với tên hợp lệ, trả chuỗi theo dạng device:NAME. Phần kiểm tra tên phải đi qua hàm tạo của domain, không tự bỏ qua hàm này.
- Import phải tuân theo hướng phụ thuộc và quy tắc internal của Go. Bài này chỉ xử lý dữ liệu trong bộ nhớ, không cần gọi mạng.


### Bài tập 2 — Giải thích

Vì sao domain không import handler để trả HTTP 400? Nếu hai package import nhau, nên chuyển interface đi đâu?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../027/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
name := "   "
return "device:" + name, nil
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

func Label(raw string) (string, error) { panic("exercise not implemented") }
func main()                            { v, err := Label(" edge-1 "); fmt.Println(v, err) }
```

### `internal/domain/name.go`

```go
// Package domain owns name invariants, without transport imports.
package domain

import "errors"

type Name string

func NewName(raw string) (Name, error) {
	if raw == "" {
		return "", errors.New("empty name")
	}
	return Name(raw), nil
}
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
