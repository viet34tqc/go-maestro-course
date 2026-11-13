# Session 050 — Bài tập: Benchmarking, profiling và fuzzing

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Normalize(s string) string
```

Hãy giữ các hành vi sau khi triển khai:

- Normalize phải bỏ khoảng trắng Unicode ở đầu/cuối rồi đổi chữ thường Unicode. Khoảng trắng giữa các từ phải được giữ, còn chuỗi rỗng vẫn là rỗng.
- Không tự bổ sung chuẩn hóa NFC hoặc kiểm tra ID vì đây không phải yêu cầu của hàm.
- Giữ các test kết quả cụ thể, các tính chất fuzz và benchmark ở trạng thái chạy được để kiểm tra đúng hành vi và đo chi phí.


### Bài tập 2 — Giải thích

Tối ưu một hàm nhanh gấp đôi có làm cả dịch vụ nhanh gấp đôi không? Fuzz kiểm tra làm hai lần cho cùng kết quả có phát hiện được hàm luôn trả chuỗi rỗng không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../050/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
func Normalize(s string) string { return "" }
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

// Normalize lowercases Unicode and trims surrounding Unicode whitespace.
func Normalize(s string) string { panic("exercise not implemented") }
func main()                     { fmt.Printf("%q\n", Normalize(" Device-A ")) }
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
