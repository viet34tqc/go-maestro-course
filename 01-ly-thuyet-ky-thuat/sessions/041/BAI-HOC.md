# Session 041 — Modules, workspaces và code generation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md); [Session 040](../040/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `BuildPlan` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một repo có thể chứa nhiều module được nối bằng workspace. Điều đó tiện khi sửa đồng thời nhiều phần, nhưng cũng có thể khiến máy cá nhân build được nhờ mã cục bộ chưa có trong môi trường CI. Trước khi chia sẻ một module, cần kiểm tra nó hoạt động với những phụ thuộc mà chính go.mod khai báo.

Toolchain là bộ công cụ Go dùng để build; workspace chọn các module cục bộ cùng tham gia. Ví dụ đầu minh họa quy tắc đơn giản của BuildPlan: bài chỉ chấp nhận không chỉ định workspace hoặc chủ động tắt nó bằng off.

## 3. Mental model

Module xác định đơn vị dependency và version; workspace nối nhiều modules khi phát triển. Generated code là đầu ra của một quy trình, nên cần biết source đầu vào, tool và lệnh tạo lại.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func normalizeWorkspace(value string) (string, bool) {
	if value != "" && value != "off" {
		return "", false
	}
	return "off", true
}
func main() {
	fmt.Println(normalizeWorkspace(""))
	fmt.Println(normalizeWorkspace("/tmp/go.work"))
}

// Output:
// off true
//  false
```

normalizeWorkspace trả off cùng true khi đầu vào rỗng, vì bài muốn chuẩn hóa cách kiểm tra thành một chế độ duy nhất. Nếu nhận đường dẫn /tmp/go.work, hàm trả chuỗi rỗng cùng false để báo cấu hình không phù hợp. Dòng in thứ hai vì vậy có khoảng trắng trước false: giá trị chuỗi đầu tiên đang rỗng.

Đây chỉ là một policy của bài học, không có nghĩa Go cấm dùng workspace. Khi phát triển nhiều module, workspace vẫn hữu ích; vấn đề là cần có thêm lần kiểm tra độc lập để không vô tình phụ thuộc thư mục chỉ tồn tại trên máy tác giả.

Ví dụ thứ hai: Một replace trỏ tới ../shared có thể dùng được trên máy tác giả nhưng không tồn tại trong Docker build hoặc CI. Module nên phụ thuộc phiên bản được phát hành hoặc đường dẫn được cung cấp có chủ ý trong build context. go.sum chỉ lưu checksum, không đóng băng toàn bộ đồ thị phiên bản như một lockfile đầy đủ.

## 5. Why & Trade-offs

Workspace có ích khi sửa nhiều module cùng lúc, nhưng nên có thêm bước kiểm tra từng module với GOWORK=off. GOTOOLCHAIN=local dùng bộ Go đã cài thay vì tự tải bộ khác, nên phiên bản cài sẵn phải đáp ứng module. go mod verify kiểm tra nội dung cache; nó không build code và không thay vet hoặc test.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/ref/mod)
- [Tài liệu chính thức 2](https://go.dev/doc/toolchain)
- [Tài liệu chính thức 3](https://pkg.go.dev/cmd/go)
