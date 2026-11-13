# Session 016 — Options struct

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách điền cấu hình mặc định mà không nhầm số 0 với giá trị chưa cung cấp.

## 2. Fundamental concepts

Struct cấu hình giúp bạn đặt tên cho từng lựa chọn thay vì truyền một danh sách số dễ nhầm. Với Options{Limit: 5}, người đọc thấy ngay số 5 là giới hạn số mục. Hàm Normalize nhận cấu hình thô, kiểm tra giá trị rồi điền mặc định để phần xử lý phía sau không phải lặp các bước ấy.

Bạn cần quy định ý nghĩa của số 0 trước khi viết Normalize. Go chỉ lưu giá trị int hiện tại, không lưu việc bên gọi đã bỏ qua trường Limit hay chủ động viết Limit: 0. Trong bài, số 0 có nghĩa là dùng mặc định; số âm được xem là lỗi và không được âm thầm thay bằng một cấu hình có vẻ hợp lệ.

Ví dụ dưới tạo input chỉ có Limit bằng 5 rồi chuẩn hóa một bản sao out. Khi đọc chương trình, hãy theo dõi Timeout ở input và out riêng biệt để thấy hàm có thể điền mặc định mà không sửa cấu hình bên gọi đang giữ. Đây là chương trình chạy độc lập.

## 3. Mental model

Options struct giống một phiếu cấu hình có tên cho từng ô. Bạn đọc được ý nghĩa ngay tại call site, nhưng vẫn cần quy tắc rõ cho field bị bỏ trống và giá trị 0 được truyền có chủ ý.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func main() {
	input := Options{Limit: 5}
	out := input
	if out.Timeout == 0 {
		out.Timeout = time.Second
	}
	if out.Limit == 0 {
		out.Limit = 20
	}
	fmt.Println(input.Timeout, out.Timeout, out.Limit)
}

// Output:
// 0s 1s 5
```

Input vẫn có Timeout bằng 0s, còn out có Timeout bằng 1s. Limit của out vẫn là 5 vì đó là giá trị dương đã được cung cấp. Việc copy struct ở đây đủ để giữ input nguyên vẹn vì cả hai trường đều là giá trị đơn giản, không chứa map hoặc slice dùng chung.

Nếu sau này cần phân biệt chưa cung cấp Limit với chủ động đặt Limit bằng 0, bạn có thể dùng *int. Đoạn bổ sung tạo một pointer nil để biểu thị chưa có giá trị; pointer trỏ tới số 0 sẽ là trường hợp khác. Đoạn này dùng trong main với import fmt.

```go
var limit *int
fmt.Println(limit == nil) // true: chưa cung cấp giá trị
```

## 5. Why & Trade-offs

Hãy tập trung việc đặt mặc định và kiểm tra cấu hình vào một bước có kết quả rõ ràng. Nếu Limit=0 phải đổi nghĩa thành không giới hạn, API cần thêm cách biểu thị chưa cung cấp, chẳng hạn pointer hoặc cặp Value/Set. Không thể lấy lại thông tin đã mất từ một int thường.

Nếu Options sau này có map hoặc slice, nhận struct bằng giá trị chỉ copy lớp ngoài. Khi Normalize được phép sửa các phần tử bên trong, bạn cần copy thêm chúng hoặc quy định rằng hàm chỉ đọc dữ liệu được chia sẻ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Struct_types](https://go.dev/ref/spec#Struct_types); [Effective Go](https://go.dev/doc/effective_go).
