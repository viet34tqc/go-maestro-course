# Session 054 — Tenant và capability routing

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt endpoint chọn provider đầu tiên với endpoint lấy mọi provider hỗ trợ. Khi viết ResolveFirst, bạn cần giữ đúng lựa chọn của tenant thay vì tự thêm fallback chỉ vì provider sau có khả năng xử lý.

## 2. Fundamental concepts

Một hệ thống nhiều khách hàng có thể dùng provider khác nhau cho mỗi tenant, tức nhóm khách hàng cần được tách dữ liệu. Ví dụ tenant a được cấu hình danh sách old rồi new. Capability là một khả năng cụ thể của provider, như đọc thiết bị; có provider đọc được nhưng không hỗ trợ reboot. Vì vậy, biết provider đã đăng ký chưa và biết nó hỗ trợ thao tác gì là hai câu hỏi khác nhau.

Resolver first coi provider đầu tiên là nơi phải thực hiện thao tác. Nếu old thiếu Reader thì nó báo lỗi, không tự chuyển sang new chỉ vì new đọc được. Resolver all phục vụ một mục đích khác: duyệt danh sách theo thứ tự và lấy các provider đáp ứng khả năng cần có. Hai cách này không thay thế nhau tùy tiện, vì fallback có thể làm request lấy dữ liệu từ nơi khác với lựa chọn của tenant.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Tenant và capability cùng tham gia chọn provider. Hãy hình dung việc chọn như một phép tra cứu có điều kiện rõ ràng, không phải fallback sang bất kỳ provider còn sống nào.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	names := []string{"old", "new"}
	canRead := map[string]bool{"new": true}
	fmt.Println("first:", canRead[names[0]])
	for _, name := range names {
		if canRead[name] {
			fmt.Println("all:", name)
		}
	}
}

// Output:
// first: false
// all: new
```

Chương trình cho thấy first trả false vì old không hỗ trợ đọc, trong khi all vẫn tìm được new. Nó chỉ minh họa cách lựa chọn, chưa xác thực tenant hoặc kiểm tra provider đã có credential đúng. Tenant dùng để định tuyến phải đến từ danh tính đã xác minh, không lấy thẳng header người gọi gửi vào. Type assertion cũng chỉ kiểm tra method của giá trị Go; constructor và test adapter vẫn phải kiểm tra cấu hình bên trong.

## 5. Why & Trade-offs

Capability routing giúp một endpoint chọn provider phù hợp với cấu hình của từng tenant mà không viết nhiều nhánh riêng trong handler. Tuy nhiên, nhóm phát triển phải quyết định endpoint muốn chọn một nơi cụ thể hay tổng hợp nhiều nơi, rồi giữ đúng lựa chọn đó trong resolver. Nếu đổi first thành all để tránh một lỗi, kết quả có thể thay cả nguồn dữ liệu lẫn thứ tự ghép dù code vẫn compile.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/ref/spec#Type_assertions).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
