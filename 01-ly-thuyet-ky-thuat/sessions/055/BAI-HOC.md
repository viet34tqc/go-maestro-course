# Session 055 — Trust boundary, AuthN và AuthZ

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nối danh tính đã xác minh với quyết định quyền trên một tài nguyên cụ thể. Khi viết Authorize, bạn cần chỉ ra vì sao token hợp lệ hoặc role đúng vẫn chưa đủ nếu tenant của tài nguyên khác tenant người gọi.

## 2. Fundamental concepts

Giả sử người dùng đăng nhập vào tenant ordinary nhưng tự thêm header x-tenant-id=admin trước khi gọi API. Nếu backend coi header đó là bằng chứng, người dùng có thể đọc nhầm dữ liệu của nhóm khác. Authentication, thường viết AuthN, xác minh người gọi là ai từ credential. Authorization, hay AuthZ, dùng danh tính đã xác minh để quyết định người đó được làm gì với tài nguyên cụ thể.

Quyết định quyền cần có thứ tự rõ: xác minh token, kiểm tra danh tính đủ thông tin, so tenant của danh tính với tài nguyên, rồi xét role cần có. Role đúng không tự cho phép bỏ qua bước so tenant, và quyền cấp tenant cũng chưa nhất thiết cho phép mọi object trong tenant. Việc decode JWT chỉ đọc nội dung token; xác thực thật còn cần chữ ký, issuer, audience, thời hạn và những kiểm tra của flow đăng nhập. Verifier trong lab được tiêm vào để kiểm tra thứ tự xử lý, không phải một trình xác minh token.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Trust boundary là nơi dữ liệu từ phía chưa tin được chuyển thành danh tính đã xác minh. Một header tự khai tên tenant chưa phải bằng chứng; authorization phải dùng identity đáng tin và resource cụ thể.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	verifiedTenant := "a"
	clientHeader := "b"
	resourceTenant := "b"
	fmt.Println("header:", clientHeader)
	fmt.Println("allowed:", verifiedTenant == resourceTenant)
}

// Output:
// header: b
// allowed: false
```

Chương trình vẫn thấy client gửi header b, nhưng quyết định allowed là false vì danh tính đã xác minh thuộc a còn tài nguyên thuộc b. Header tự khai không được dùng để thay tenant đã xác minh. Gateway cần bỏ hoặc ghi đè những header nhận diện do client gửi, và backend chỉ tin metadata khi xác thực được kênh gọi từ gateway. Nếu backend còn đường truy cập trực tiếp bỏ qua gateway thì chỉ đổi tên header chưa giải quyết được vấn đề.

## 5. Why & Trade-offs

Mọi API có dữ liệu riêng theo khách hàng đều cần nối xác thực danh tính với kiểm tra quyền trên tài nguyên. Khi credential hợp lệ nhưng tenant tài nguyên khác tenant người dùng, backend vẫn phải từ chối; đó là tình huống mà chỉ kiểm tra đăng nhập không đủ. Cấu hình gateway, kênh gọi tới backend và test header giả cần phối hợp để danh tính được xác minh không bị dữ liệu tự khai thay thế.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
