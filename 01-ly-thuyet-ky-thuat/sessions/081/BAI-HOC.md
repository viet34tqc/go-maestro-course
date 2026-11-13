# Session 081 — OpenTelemetry, Prometheus và observability

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ chọn dữ liệu phù hợp cho trace, log và metric để vừa tìm được nguyên nhân vừa tránh số series tăng không giới hạn. Hàm Observe giúp luyện nhóm method/status thành tập hữu hạn và đếm đúng khi nhiều goroutine gọi cùng lúc.

## 2. Fundamental concepts

Khi một request chậm, chỉ biết HTTP trả 500 chưa cho biết nó chậm ở gateway, provider hay database. Trace nối các bước của request thành các span, còn metrics tổng hợp tần suất, lỗi và thời gian qua nhiều request. Logs giữ những sự kiện cụ thể với tên field để người vận hành tra chi tiết. OpenTelemetry, Prometheus và slog hỗ trợ ba phần này, nhưng chúng không tự liên kết chỉ vì cùng nằm trong một deployment.

Context phải được lấy từ request vào rồi truyền tiếp khi gọi upstream để các span thuộc cùng trace. Nếu client helper đổi sang context.Background, nó có thể làm upstream bắt đầu trace khác dù root trace vẫn tồn tại. Trace ID chỉ giúp nối dấu vết, không phải credential để quyết định quyền, nên caller tự đặt traceparent không đổi được danh tính. Khi ghi span hoặc log cũng phải lọc token và giới hạn dữ liệu thay vì ghi mọi metadata hoặc body.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Một trace nối các spans bằng context được truyền giữa các bước. Metrics gom nhiều request thành số liệu, nên labels phải có số lượng giá trị được kiểm soát thay vì chứa mọi user ID.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	counts := map[string]int{}
	for i := 0; i < 1000; i++ {
		rawPath := fmt.Sprintf("/devices/%d", i)
		_ = rawPath
		counts["get_device:2xx"]++
	}
	fmt.Println(len(counts), counts["get_device:2xx"])
}

// Output:
// 1 1000
```

Chương trình xử lý một nghìn path khác nhau nhưng chỉ tạo một key get_device:2xx, nên số series không tăng theo số thiết bị. Nếu thêm device_id vào label, Prometheus phải giữ nhiều tổ hợp giá trị, và histogram còn nhân thêm buckets khiến bộ nhớ cùng truy vấn đắt hơn. RED là rate, errors và duration cho request; duration thường ghi bằng giây, còn method và status nên được nhóm thành tập hữu hạn. Chi tiết ID phù hợp hơn với log có quyền truy cập hoặc trace được sampling, không nhất thiết với metric label.

## 5. Why & Trade-offs

Trace, metrics và logs phù hợp với những câu hỏi khác nhau nên cần được nối bằng context và các thông tin tương quan ổn định. Metric có label ít giá trị giúp nhìn toàn hệ thống, còn log hoặc trace giữ chi tiết của một request. Khi triển khai, nhóm phát triển cần tính cả sampling, exporter và shutdown để dữ liệu chẩn đoán không mất ngay lúc service đang gặp vấn đề hoặc bị dừng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional