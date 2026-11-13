# Session 078 — Authorino, API keys và RBAC

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt xác minh credential với kiểm tra quyền trên tài nguyên trong đúng tenant. Khi viết Authorize, bạn cần giữ bước so tenant trước nhánh cho phép theo role để operator không vượt sang dữ liệu khách hàng khác.

## 2. Fundamental concepts

Giả sử một operator của tenant a được phép reboot thiết bị nhưng gửi request tới thiết bị thuộc tenant b. Role operator hợp lệ không có nghĩa người đó được chạm vào mọi thiết bị trong hệ thống. AuthN xác minh credential để biết danh tính, còn AuthZ so danh tính và quyền với tài nguyên cụ thể. Authorino có thể tham gia các quyết định này ở gateway, nhưng backend vẫn cần hiểu nguồn metadata nào được phép tin.

Thứ tự kiểm tra trong lab là có tenant đã xác minh, tenant đó khớp tài nguyên, rồi mới xét role và permission. Viewer chỉ read, operator read hoặc reboot trong cùng tenant, còn role hoặc permission lạ bị từ chối mặc định. Tenant thật của tài nguyên phải lấy từ dữ liệu đáng tin, không dùng lại tenant do client tự ghi vào body. Header x-tenant-id=b cũng không được thay tenant a mà credential đã xác minh.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Authentication cho biết ai đang gọi; authorization quyết định người đó được làm gì với resource nào. Policy engine chỉ đáng tin khi identity và thuộc tính resource đầu vào đã được xác minh đúng boundary.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	allow := func(userTenant, resourceTenant, role, action string) bool {
		if userTenant == "" || userTenant != resourceTenant {
			return false
		}
		return role == "viewer" && action == "read" ||
			role == "operator" && (action == "read" || action == "reboot")
	}
	fmt.Println(allow("a", "b", "operator", "reboot"))
	fmt.Println(allow("a", "a", "operator", "reboot"))
}

// Output:
// false
// true
```

Chương trình từ chối operator a trên tài nguyên b trước khi cho phép cùng thao tác trên tài nguyên a. Kết quả này cho thấy bước so tenant áp dụng cho cả role có quyền cao, không chỉ viewer. Trong hệ thống thật, gateway cần bỏ header giả và backend cần xác thực kênh gọi để không có đường đi vòng qua policy. Credential được AuthN chấp nhận chỉ là điểm bắt đầu cho quyết định quyền, chưa phải lý do trả mọi dữ liệu.

## 5. Why & Trade-offs

Authorino có thể gom việc kiểm tra credential và policy ở gateway để nhiều service dùng chung cách vào hệ thống. Điều này không bỏ được nhu cầu biết tenant thật của tài nguyên và bảo vệ đường gọi từ gateway tới backend. Nếu credential hợp lệ bị hiểu thành có mọi quyền, một người dùng đã đăng nhập vẫn có thể truy cập ngoài phạm vi được cấp.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional