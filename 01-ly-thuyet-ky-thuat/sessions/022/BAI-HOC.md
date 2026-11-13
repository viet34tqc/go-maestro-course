# Session 022 — io.Reader, io.Writer và streaming

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách copy dữ liệu có giới hạn, giữ dữ liệu đã đọc khi có lỗi và phát hiện quá cỡ.

## 2. Fundamental concepts

io.Reader là thành phần đọc dữ liệu vào một buffer, tức vùng nhớ tạm do bên gọi đưa vào. Read trả n cho biết số byte vừa được điền và err cho biết tình trạng đọc. Hai kết quả phải được xét cùng nhau: một lần đọc hợp lệ có thể trả n>0 cùng io.EOF hoặc một lỗi khác, nên cần xử lý phần buf[:n] trước khi quyết định dừng vì lỗi.

io.Writer là nơi nhận dữ liệu được ghi ra, chẳng hạn file, socket hoặc bytes.Buffer. Ghi từng phần thay vì giữ toàn bộ đầu vào trong bộ nhớ gọi là streaming. Nếu Writer ghi ít hơn số byte cần ghi, kết quả ấy cũng phải được xử lý như ghi thiếu chứ không thể mặc định cả phần dữ liệu đã được gửi thành công.

io.LimitReader giúp chặn lượng dữ liệu được đọc nhưng chỉ đọc tối đa max byte chưa chứng minh nguồn hết dữ liệu. Để phân biệt một nguồn có đúng max byte với nguồn còn thêm dữ liệu, CopyBounded đọc thử một byte sau phần đã copy. Byte đọc thêm dùng để kiểm tra kích thước, không được ghi vào đầu ra.

Chương trình dưới giới hạn phần được ghi ở ba byte trong khi nguồn có bốn byte. Sau khi copy abc, nó thử đọc thêm đúng một byte và bỏ byte kiểm tra ấy. Bạn chạy chương trình để theo dõi riêng dữ liệu đầu ra và số byte nguồn còn lại.

## 3. Mental model

Reader và Writer mô tả luồng bytes theo từng đợt. Một lần Read không hứa trả toàn bộ dữ liệu; hãy theo dõi cả số bytes đã đọc lẫn error, đặc biệt khi dữ liệu và io.EOF cùng được trả về.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func main() {
	src := strings.NewReader("abcd")
	var dst bytes.Buffer
	n, err := io.Copy(&dst, io.LimitReader(src, 3))
	extra, probeErr := io.CopyN(io.Discard, src, 1)
	fmt.Println(n, dst.String(), err)
	fmt.Println(extra, probeErr, src.Len())
}

// Output:
// 3 abc <nil>
// 1 <nil> 0
```

Dòng đầu cho biết đã ghi ba byte abc và không gặp lỗi trong bước copy. Dòng sau cho biết lần đọc thử lấy được một byte, nên nguồn thực sự vượt giới hạn và không còn byte nào sau probe. CopyBounded dùng kết quả đó để trả ErrTooLarge, đồng thời giữ nguyên ba byte đã ghi.

Đoạn bổ sung đọc abc bằng buffer chỉ chứa được hai byte. Lần đọc đầu lấy ab, lần tiếp lấy c; cả hai đều là dữ liệu cần xử lý dù lần sau ít hơn kích thước buffer. Bạn dùng import strings và fmt, đặt đoạn trong main; reader khác còn có thể trả phần cuối cùng cùng lỗi.

```go
r := strings.NewReader("abc")
buf := make([]byte, 2)
n, err := r.Read(buf)
fmt.Println(n, string(buf[:n]), err) // 2 ab <nil>
n, err = r.Read(buf)
fmt.Println(n, string(buf[:n]), err) // 1 c <nil>
```

## 5. Why & Trade-offs

Khi đang ghi trực tiếp vào Writer bất kỳ, không có cách hoàn tác chung để xóa phần đã ghi nếu sau đó phát hiện đầu vào quá lớn. Muốn chỉ công bố đầu ra sau khi hợp lệ, bạn cần bộ nhớ có giới hạn, file tạm hoặc nơi ghi có giao dịch. Việc đọc thử còn lấy thêm một byte khỏi nguồn, nên bên gọi không được giả định byte ấy vẫn chờ cho lần đọc sau.

Lời giải dùng LimitReader rồi CopyN một byte để tránh phép cộng max+1 có thể tràn int64. Nếu ghi lỗi thì hàm dừng ngay; nếu đọc thử không lấy được byte nào nhưng gặp lỗi riêng, lỗi ấy phải được trả lại. Hàm không Close src/dst vì trách nhiệm đó vẫn thuộc bên gọi; reader không tiến triển đúng quy tắc io và con trỏ nil bên trong interface nằm ngoài yêu cầu hỗ trợ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: io@go1.25.0#Reader](https://pkg.go.dev/io@go1.25.0#Reader); [Go official: io@go1.25.0#Copy](https://pkg.go.dev/io@go1.25.0#Copy); [Go official: io@go1.25.0#LimitReader](https://pkg.go.dev/io@go1.25.0#LimitReader).
