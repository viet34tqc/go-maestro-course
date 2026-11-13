# Session 046 — Embedded resources, locales và fallback

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Translate` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một chương trình đọc locales/en.json bằng đường dẫn tương đối sẽ phụ thuộc thư mục mà người dùng đứng khi chạy. Build thành công không bảo đảm tệp đó có mặt ở nơi chạy binary. go:embed giải quyết tình huống này bằng cách đóng gói nội dung tệp vào binary ngay lúc build.

Locale là lựa chọn ngôn ngữ; fallback là cách dùng bản dịch dự phòng khi thiếu dữ liệu. Ví dụ đầu dùng map để giải thích quy tắc fallback từng key trước khi xem cách lab đọc tệp đã embed.

## 3. Mental model

Embedded assets đi theo binary như một phần của artifact. Fallback là chuỗi lựa chọn có thứ tự; thiếu locale mong muốn phải dẫn tới lựa chọn đã định, không phải kết quả phụ thuộc thứ tự duyệt map.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	vi := map[string]string{"hello": "Chào {name}"}
	en := map[string]string{"hello": "Hello {name}", "ready": "Ready"}
	text, ok := vi["ready"]
	if !ok {
		text = en["ready"]
	}
	fmt.Println(text)
	fmt.Println(strings.ReplaceAll(vi["hello"], "{name}", "An"))
}

// Output:
// Ready
// Chào An
```

Map vi có hello nhưng không có ready, nên phép tìm ready trả ok bằng false. Nhánh if lấy riêng key đó từ en và chương trình in Ready. Dòng sau dùng strings.ReplaceAll để thay placeholder {name} trong lời chào tiếng Việt bằng An, cho kết quả Chào An.

Điểm đáng chú ý là thiếu một key không buộc ta bỏ cả ngôn ngữ vi. Lab áp dụng cùng quy tắc trên dữ liệu JSON đã đóng gói: chọn ngôn ngữ hợp lệ, tìm key tại đó rồi chỉ dự phòng key còn thiếu bằng en.

Ví dụ thứ hai: Nếu người dùng chọn fr ngoài danh sách en/vi, lab dùng en ngay từ đầu. Nếu chọn vi và chỉ thiếu ready, chỉ key ready được lấy từ en còn hello vẫn là tiếng Việt. Giữ assets bên cạnh mã khi build, vì go:embed cần tìm thấy tệp lúc biên dịch chứ không phải lúc binary đã chạy.

## 5. Why & Trade-offs

Embed phù hợp với tài nguyên đi cùng phiên bản binary, như bản dịch mặc định. Nếu cần chỉnh dữ liệu khi chương trình đang chạy, phải thiết kế nguồn đọc ngoài riêng; sửa tệp cạnh binary không đổi phần đã embed. Danh sách ngôn ngữ cho phép còn ngăn đầu vào tùy ý trở thành đường dẫn tệp.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/embed)
- [Tài liệu chính thức 2](https://go.dev/blog/strings)
