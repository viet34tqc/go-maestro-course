# Session 049 — Health và observability

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Probe` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một service có thể còn chạy nhưng tạm thời không nên nhận việc mới, chẳng hạn đang dừng hoặc DB cần thiết chưa sẵn sàng. Nếu dùng chung một cờ cho mọi trạng thái, hệ thống điều phối có thể khởi động lại service chỉ vì dependency tạm lỗi. Health check vì vậy thường tách ba câu hỏi.

Liveness hỏi tiến trình còn hoạt động không; startup hỏi khởi tạo đã xong chưa; readiness hỏi lúc này có nên gửi request mới vào không. Ví dụ đầu chỉ tính readiness từ ba cờ tương ứng.

## 3. Mental model

Observability giúp trả lời hệ thống đang phục vụ người dùng ra sao. Logs mô tả sự kiện, metrics gom số lượng theo thời gian, traces nối các bước của một request; ba loại bằng chứng bổ sung cho nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func ready(started, available, draining bool) bool {
	return started && available && !draining
}
func main() {
	fmt.Println(ready(true, true, false))
	fmt.Println(ready(true, true, true))
}

// Output:
// true
// false
```

Hàm ready yêu cầu started và available đều true, đồng thời draining phải false. Lời gọi đầu in true vì service đã khởi tạo, có thể phục vụ và chưa dừng. Lời gọi sau chỉ đổi draining thành true nhưng kết quả đã thành false: service cần hoàn tất việc cũ thay vì nhận thêm request.

Điều đó không có nghĩa startup quay về trạng thái chưa xong. Khởi tạo là việc đã hoàn tất trong quá khứ, còn readiness phản ánh khả năng nhận việc hiện tại. Bài Probe chuyển những câu hỏi này thành mã HTTP cụ thể.

Ví dụ thứ hai: DB ngắt kết nối tạm thời có thể làm readiness false nếu service cần DB để nhận việc mới. Liveness không tự phải thất bại trong tình huống đó, vì restart service chưa chắc sửa được DB. Tách hai probe giúp tránh vòng lặp restart không cần thiết.

## 5. Why & Trade-offs

Các probe giúp hệ thống điều phối chọn đúng hành động: đợi khởi tạo, ngừng gửi request hoặc khởi động lại tiến trình. atomic.Bool làm từng lần đọc/ghi cờ an toàn, nhưng đọc nhiều cờ riêng không tự tạo một snapshot chung. Hãy dùng mô hình trạng thái đủ rõ cho yêu cầu thay vì gộp mọi lỗi thành một cờ khỏe/không khỏe.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://kubernetes.io/docs/concepts/workloads/pods/probes/)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
