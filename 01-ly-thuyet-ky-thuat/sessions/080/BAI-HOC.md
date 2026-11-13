# Session 080 — Envoy, xDS và rate limiting

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu route cần cluster tương ứng trong bản cấu hình và vì sao phải kiểm tra trước khi thay Active. Qua Publish, bạn cần phân biệt bản cập nhật hợp lệ trong lab với ACK/NACK thực sự từ Envoy.

## 2. Fundamental concepts

Khi địa chỉ backend hoặc route thay đổi, xDS cho phép control plane gửi cấu hình mới tới Envoy mà không restart proxy. Snapshot là một bản cấu hình gom những resource liên quan, chẳng hạn route cùng cluster mà route sử dụng. Nếu route xuất hiện trước cluster cần có, request có thể bị đẩy vào cấu hình chưa đầy đủ. Vì vậy phải tạo bản mới riêng và kiểm tra đủ tham chiếu trước khi đưa nó vào dùng.

Ví dụ Active đang là v1 với route /devices tới rpc, còn v2 có route trỏ missing nhưng không có cluster đó. Hàm phải từ chối v2 và giữ v1, không xóa Active rồi mới kiểm tra từng route. Khi nhận bản hợp lệ, copy maps để caller sửa input sau này không làm cấu hình đang phục vụ đổi theo. Với server nhiều goroutine, còn cần đồng bộ lúc thay bản cấu hình để người đọc không thấy trạng thái đang xây dở.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Proxy áp dụng policy trên traffic dựa vào cấu hình mà control plane gửi tới. Hãy tách tính hợp lệ của cấu hình, trạng thái rollout và sức khỏe backend; mỗi thứ cần một cách quan sát khác nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	clusters := map[string]string{"rpc": "localhost:9000"}
	for _, cluster := range []string{"rpc", "missing"} {
		_, exists := clusters[cluster]
		fmt.Println(cluster, exists)
	}
}

// Output:
// rpc true
// missing false
```

Chương trình tìm được rpc nhưng không tìm được missing, minh họa điều kiện tham chiếu cần qua trước khi publish. Với protocol xDS thật, ACK và NACK liên quan response, version và nonce mà Envoy trao đổi với management server. ACK chỉ nói Envoy chấp nhận cấu hình tương ứng, không chứng minh upstream healthy, auth đúng hoặc response đúng schema. LastRejected của lab ghi lỗi kiểm tra tại chỗ, chưa phải một NACK từ Envoy.

## 5. Why & Trade-offs

xDS hữu ích khi route hoặc service thay đổi thường xuyên mà proxy cần tiếp tục phục vụ. Nhóm vận hành cần theo dõi cả version đang dùng lẫn lý do cấu hình bị từ chối để biết rollout thực sự đã tiến tới đâu. Hệ thống nhỏ ít thay đổi có thể dùng cấu hình tĩnh đơn giản hơn, còn việc chọn xDS không thay cho kiểm tra route và upstream sau khi Envoy ACK.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional