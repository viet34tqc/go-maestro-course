# Session 015 — Constructor validation

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách kiểm tra URL trước khi tạo Endpoint. Bạn cũng sẽ biết cách hiểu giới hạn của kiểm tra cú pháp.

## 2. Fundamental concepts

Hàm khởi tạo có thể nhận dữ liệu thô, kiểm tra nó rồi mới trả một giá trị phù hợp để dùng tiếp. Endpoint trong bài giữ chuỗi URL trong trường raw không xuất ra ngoài package, nên package khác không thể trực tiếp gán lại trường đó sau khi đã kiểm tra. Tuy vậy, bạn vẫn có thể tạo giá trị Endpoint rỗng bằng var, nên cần dùng kết quả constructor đúng cách.

Phân tích được URL chưa có nghĩa URL đáp ứng yêu cầu của ứng dụng. Chẳng hạn, /devices là một đường dẫn hợp lệ nhưng chưa có scheme và hostname để gửi HTTP tới máy chủ. Bài yêu cầu URL tuyệt đối dùng http hoặc https, có hostname và không có phần tên đăng nhập/mật khẩu trong URL.

Ví dụ sau dùng url.Parse rồi kiểm tra các phần của hai chuỗi URL. Địa chỉ đầu chỉ rõ giao thức và máy chủ, còn địa chỉ sau chỉ có đường dẫn. Bạn chạy chương trình để thấy vì sao chỉ kiểm tra lỗi của Parse chưa đủ quyết định có chấp nhận địa chỉ hay không.

## 3. Mental model

Constructor là một điểm kiểm soát trước khi state được đưa vào dùng. Kiểm tra điều kiện tại đây giúp phần xử lý phía sau bớt phải đoán đối tượng đã được chuẩn bị đúng hay chưa.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	for _, raw := range []string{"https://example.com/devices", "/devices"} {
		u, err := url.Parse(raw)
		valid := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
		fmt.Println(valid)
	}
}

// Output:
// true
// false
```

Dòng đầu là true vì URL dùng https và có hostname. Dòng sau là false vì /devices không đáp ứng điều kiện URL tuyệt đối mà bài cần. Cả hai trường hợp cho thấy kiểm tra cú pháp của thư viện và kiểm tra yêu cầu ứng dụng là hai bước liên quan nhưng không giống nhau.

Đoạn bổ sung phân tích URL có user:pass trước hostname. u.User khác nil cho biết URL chứa thông tin đăng nhập; NewEndpoint phải từ chối trường hợp ấy theo yêu cầu bài. Bạn dùng đoạn này trong main và giữ import net/url cùng fmt.

```go
u, _ := url.Parse("https://user:pass@example.com")
fmt.Println(u.User != nil) // true: bài tập phải từ chối
```

## 5. Why & Trade-offs

Kiểm tra URL trong constructor giúp lỗi cấu hình được phát hiện sớm mà không cần gửi request thật. Nó không chứng minh máy chủ đang hoạt động và cũng không tự ngăn SSRF, tức việc ứng dụng bị lợi dụng để gọi tới địa chỉ nội bộ hoặc địa chỉ không được phép. Nếu nhận URL từ nguồn không đáng tin, cần thêm quy tắc host/IP, DNS và redirect ở nơi thực sự gửi request.

Không nên coi việc ping máy chủ trong constructor là thay thế cho kiểm tra cú pháp. Khả năng truy cập có thể đổi ngay sau lần ping, và việc chờ mạng sẽ làm khởi tạo cùng test khó kiểm soát hơn. Khi cần kiểm tra sức khỏe dịch vụ, hãy thực hiện như một thao tác riêng có context và timeout.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Exported_identifiers](https://go.dev/ref/spec#Exported_identifiers); [Effective Go](https://go.dev/doc/effective_go).
