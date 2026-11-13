# Session 069 — Control plane và data plane

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt được phần tạo cấu hình với phần dùng cấu hình để chuyển request. Khi viết ApplySnapshot, bạn cần giữ bản tốt đang phục vụ nếu bản cập nhật mới sai, đồng thời tránh để caller sửa lại dữ liệu đã đưa vào dùng.

## 2. Fundamental concepts

Giả sử gateway đang chuyển request `/devices` tới service devices, rồi người vận hành muốn đổi địa chỉ của service đó. Nếu mỗi lần đổi đều phải dừng Envoy, những request đang chạy có thể bị ảnh hưởng. Control plane là phần tạo và phân phối cấu hình, còn data plane là phần dùng cấu hình đó để xử lý từng request. Tách hai phần giúp Envoy tiếp tục phục vụ bằng cấu hình tốt đã có ngay cả khi tạm mất kết nối với nơi quản lý cấu hình.

Cấu hình thường được gom thành snapshot, tức một bản dữ liệu mô tả các route và nơi chúng trỏ tới tại một thời điểm. Khi nhận bản mới, hệ thống cần kiểm tra toàn bộ bản đó trước khi thay bản đang dùng. Chẳng hạn, bản v2 có route trỏ tới cluster chưa tồn tại thì phải bị từ chối, còn v1 tiếp tục phục vụ. Việc tạo bản sao cũng quan trọng: nếu caller sửa map đầu vào sau khi lưu, cấu hình đang chạy không được đổi theo.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Control plane quyết định cấu hình; data plane dùng cấu hình để phục vụ traffic. Một bản cập nhật lỗi không nên làm mất bản tốt đang chạy, và việc gửi cấu hình thành công chưa chứng minh request thực sự đi được.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	routes := map[string]string{"/devices": "devices"}
	next := map[string]string{}
	for path, backend := range routes {
		next[path] = backend
	}
	routes["/devices"] = "broken"
	fmt.Println(next["/devices"])
}

// Output:
// devices
```

Trong chương trình, map `next` là bản sao dùng để phục vụ, còn `routes` là dữ liệu mà caller vẫn giữ. Sau khi caller đổi route sang broken, kết quả vẫn in devices vì hai map không dùng chung vùng lưu entry. Ví dụ này chạy tuần tự; server có nhiều goroutine còn cần cách đồng bộ khi thay bản cấu hình. Với xDS thật, ACK chỉ nói Envoy chấp nhận response cấu hình tương ứng, chưa chứng minh backend sống hoặc request đi hết đường thành công.

## 5. Why & Trade-offs

Việc tách control plane có ích khi người vận hành thường xuyên đổi route hoặc địa chỉ backend mà vẫn muốn proxy tiếp tục phục vụ. Đổi lại, một bản cấu hình cần thời gian tới các data plane nên các pod có thể tạm dùng version khác nhau. Khi theo dõi rollout, hãy xem version đang phục vụ và tuổi cấu hình của từng pod để biết thay đổi đã tới đâu, thay vì chỉ nhìn lần gửi thành công của control plane.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
