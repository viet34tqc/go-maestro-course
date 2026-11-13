# Session 060 — Shared resource loader và projection

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ dùng một lần fetch để tạo nhiều góc nhìn từ cùng dữ liệu upstream. Khi viết LoadViews, bạn cần giữ dữ liệu dùng chung không bị một projection hoặc caller sửa làm ảnh hưởng phần khác.

## 2. Fundamental concepts

Một trang có thể hiển thị tên thiết bị, tốc độ và các tags từ cùng một response lớn của upstream. Nếu summary và chart tự fetch riêng, chúng vừa tốn hai cuộc gọi vừa có thể nhìn hai thời điểm khác nhau. Shared loader là phần lấy một bản dữ liệu rồi tạo nhiều góc nhìn từ bản đó. Projection là bước chọn hoặc đổi một phần dữ liệu đã có, chẳng hạn chỉ lấy tên và tags để làm summary.

Dùng chung dữ liệu cần đi cùng quy tắc ai được sửa nó. Nếu summary giữ cùng slice tags với bản raw rồi đổi phần tử đầu, chart hoặc cache cũng có thể thấy thay đổi đó. Copy struct không tự copy vùng nhớ mà slice, map hoặc pointer trỏ tới. Lab copy tags trước khi trả để người nhận có thể sửa mà không làm biến đổi bản upstream đã dùng cho các projection khác.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Một resource có thể được fetch một lần rồi tạo nhiều projections. Phân biệt identity của dữ liệu gốc với hình dạng caller muốn nhận để tránh gọi upstream lặp lại chỉ vì hai màn hình dùng khác fields.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	raw := []string{"online"}
	summary := append([]string(nil), raw...)
	summary[0] = "offline"
	fmt.Println(raw[0], summary[0])
}

// Output:
// online offline
```

Chương trình in raw vẫn là online trong khi summary đã thành offline, vì hai slice có backing array riêng. Nếu bỏ bước copy, cả hai có thể cùng thành offline và một unit test chỉ chạy từng projection với input riêng sẽ không phát hiện. Shared loader chưa phải cache: request sau vẫn có thể fetch lại, còn coalescing chỉ gom những lần fetch đang cùng chạy. Nếu thêm hai cơ chế này, key phải bao gồm tenant và các thông tin quyền khiến kết quả thay đổi.

## 5. Why & Trade-offs

Shared loader có ích khi nhiều phần của cùng response cần nhìn một bản dữ liệu upstream. Lợi ích chỉ được giữ nếu projection không âm thầm sửa bản chung rồi làm phần khác nhận dữ liệu đã đổi. Vì vậy, trước khi trả map hoặc slice, nhóm phát triển cần chọn rõ người nhận chỉ được đọc hay được sửa trên bản copy của mình.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/slices-intro).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
