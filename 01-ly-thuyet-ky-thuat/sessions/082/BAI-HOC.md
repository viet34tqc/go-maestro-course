# Session 082 — Codegen, Compose, CI và Kubernetes deployment

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nối thay đổi schema với generated code, descriptor, image và cấu hình thực sự được triển khai. Qua Drain, bạn cần giữ cửa nhận việc mới đóng trong khi chờ request cũ, rồi giải thích quá trình tắt service cần thêm những bước nào ngoài readiness.

## 2. Fundamental concepts

Một thay đổi protobuf chỉ tới được người dùng khi generated Go, descriptor, binary và container image cùng chứa phiên bản phù hợp. Nếu binary có method mới mà descriptor trong image vẫn cũ, gRPC trực tiếp có thể chạy được nhưng HTTP qua transcoder vẫn lỗi. Vì vậy pipeline cần tạo các artifact, tức những bản sinh ra để build hoặc phát hành, từ input và tool version đã xác định. go.work giúp phát triển nhiều module, còn GOWORK=off trong ví dụ học tập giữ lab khỏi vô tình dùng module từ workspace khác.

Khi chạy container, localhost là chính container đó, nên một service gọi Redis bên cạnh cần tên service Compose thay vì localhost. Runtime image gọi HTTPS còn cần CA certificates, và cache CI chỉ giúp tăng tốc chứ không thay artifact phát hành gắn với commit. Kubernetes/Kustomize giúp mô tả cấu hình triển khai, nhưng render thành công chưa chứng minh scheduling, secrets và network thật đã hoạt động. Startup probe chờ khởi động, readiness quyết định có nhận traffic, còn liveness giúp quyết định có cần restart process.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Deployment là giai đoạn nhiều instances và nhiều version có thể cùng sống. Readiness điều khiển việc nhận traffic, còn drain xử lý việc đã nhận; cần phối hợp cả hai với thời hạn chấm dứt process.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	draining, active := false, 1
	enter := func() bool {
		if draining {
			return false
		}
		active++
		return true
	}
	draining = true
	fmt.Println(enter(), active)
	active--
	fmt.Println("finished:", active == 0)
}

// Output:
// false 1
// finished: true
```

Chương trình đóng cửa nhận việc mới khi draining=true nên Enter trả false, nhưng request cũ vẫn được hoàn tất trước khi active về 0. Đây là lý do readiness=false rồi kill ngay chưa bảo vệ request đang chạy: thay đổi routing cần thời gian lan truyền và không tự đợi handler hoàn tất. Service phải dừng nhận việc, đợi trong grace period hữu hạn, rồi force stop nếu hết hạn, đồng thời dừng HTTP/gRPC/WebSocket đúng API và đợi goroutine thoát. Sau đó mới dọn tài nguyên và flush telemetry; context hết hạn không tự giết công việc không hợp tác.

## 5. Why & Trade-offs

Compose giúp dựng dependencies cục bộ có thể lặp lại, còn Kubernetes/Kustomize giúp mô tả cách triển khai theo môi trường. Các công cụ này vẫn cần binary, descriptor và cấu hình khớp phiên bản để artifact chạy giống thứ đã kiểm tra. Một quá trình deploy bình thường cũng có thể cắt request nếu thiếu drain, nên probes và thứ tự shutdown phải được kiểm chứng cùng đường traffic thật.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional