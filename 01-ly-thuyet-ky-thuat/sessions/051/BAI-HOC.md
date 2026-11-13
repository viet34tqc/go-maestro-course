# Session 051 — Developer experience và documentation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 050](../050/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Run` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một lệnh dễ dùng cần báo rõ cú pháp hợp lệ và trả lỗi mà nơi gọi có thể xử lý. Nếu hàm xử lý lệnh tự gọi os.Exit, test hoặc chương trình đang dùng nó sẽ bị dừng theo. Tách phần xử lý khỏi main giúp kiểm tra và tái sử dụng dễ hơn.

io.Writer là interface cho những nơi nhận dữ liệu ghi, như màn hình, tệp hoặc bytes.Buffer. Ví dụ đầu truyền một buffer vào run để xem chính xác dòng chữ mà lệnh tạo ra.

## 3. Mental model

Developer experience là quãng đường từ checkout tới hiểu và chạy được project. Một hướng dẫn tốt ghi rõ đầu vào, lệnh thực hiện và kết quả mong đợi, để người sau không phải đoán từ máy tác giả.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"fmt"
	"io"
)

func run(name string, out io.Writer) error {
	_, err := fmt.Fprintf(out, "checked %s\n", name)
	return err
}
func main() {
	var out bytes.Buffer
	err := run("edge-1", &out)
	fmt.Print(out.String())
	fmt.Println(err)
}

// Output:
// checked edge-1
// <nil>
```

Hàm run gọi fmt.Fprintf để ghi checked, tên thiết bị và ký tự xuống dòng vào out. Nó trả lại lỗi ghi, vì một writer có thể thất bại dù tên đầu vào đúng. Trong main, bytes.Buffer nhận dữ liệu trong bộ nhớ; Print đưa nội dung ấy ra màn hình rồi Println in lỗi nil.

Điểm quan trọng là run không cần biết out có phải màn hình hay không. Test có thể dùng buffer để so sánh nội dung hoặc writer giả luôn trả lỗi để kiểm tra việc truyền lỗi. Bài Run còn yêu cầu kiểm tra tham số trước khi ghi.

Ví dụ thứ hai: Khi nhận check cùng NAME chỉ có khoảng trắng, Run cần trả lỗi trước khi ghi bất cứ gì. Test dùng bytes.Buffer để kiểm tra buffer vẫn rỗng. Với writer giả trả lỗi, test còn kiểm tra lỗi ấy được chuyển nguyên lên bên gọi.

## 5. Why & Trade-offs

Tách Run khỏi main phù hợp khi lệnh cần test bằng dữ liệu giả hoặc được dùng lại từ nơi khác. Run chỉ trả lỗi, còn main quyết định hiển thị và mã thoát. Bài chỉ yêu cầu chặn writer interface nil; một writer có kiểu riêng nhưng chứa con trỏ nil vẫn cần caller sử dụng đúng theo kiểu đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/testing)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
