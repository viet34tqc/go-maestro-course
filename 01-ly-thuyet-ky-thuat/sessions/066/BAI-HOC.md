# Session 066 — Strangler migration và compatibility

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ định tuyến nhóm tenant pilot sang backend mới mà không làm request lỗi âm thầm chạy thêm ở legacy. Qua RouteMigration, bạn cần phân biệt quay traffic về đường cũ với phục hồi dữ liệu đã thay đổi.

## 2. Fundamental concepts

Khi thay hệ thống cũ bằng hệ thống mới, chuyển toàn bộ khách hàng trong một lần có thể làm phạm vi sự cố quá lớn. Strangler migration là cách chuyển dần từng phần traffic, chẳng hạn chỉ bật backend mới cho tenant pilot. Các tenant còn lại tiếp tục dùng legacy trong lúc nhóm phát triển so dữ liệu và theo dõi lỗi của đường mới. Flag điều khiển nơi nhận request, nên lựa chọn tenant phải đến từ danh tính đáng tin.

Việc chuyển dần không có nghĩa cứ gặp lỗi ở backend mới là tự gọi backend cũ. Ví dụ modern đã nhận POST rồi response bị mất, legacy nhận thêm request có thể làm tác vụ được thực hiện hai lần. Lab cố ý trả nguyên lỗi modern để không che mất kết quả chưa xác định. Với read, có thể thiết kế fallback riêng nếu quyền truy cập, độ mới dữ liệu và cách hiểu response đều phù hợp, nhưng đó phải là quyết định rõ ràng của endpoint.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Strangler migration chuyển từng phần traffic sang implementation mới. Ranh giới chuyển đổi và cách quay lại phải rõ; cùng response shape chưa đủ nếu legacy có quy tắc dữ liệu khác.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	enabled := map[string]bool{"pilot": true}
	for _, tenant := range []string{"pilot", "normal"} {
		backend := "legacy"
		if enabled[tenant] {
			backend = "modern"
		}
		fmt.Println(tenant, backend)
	}
}

// Output:
// pilot modern
// normal legacy
```

Output cho thấy pilot chỉ được chọn modern, còn normal chỉ được chọn legacy. Ví dụ này không thực hiện tác dụng phụ, nhưng hàm bài tập phải bảo đảm mỗi request chỉ gọi đúng backend đã chọn và giữ lỗi từ nơi đó. Tắt flag chỉ đổi traffic tương lai, không xóa những gì backend mới đã ghi trước đó. Vì vậy rollback cần cả kế hoạch đối chiếu dữ liệu hoặc theo dõi operation, không chỉ một nút đổi route.

## 5. Why & Trade-offs

Chuyển traffic theo nhóm pilot giúp nhóm phát triển so hành vi của hệ thống mới trước khi ảnh hưởng nhiều khách hàng. Cách này chỉ giảm phạm vi rủi ro nếu theo dõi được lỗi và xác định rõ dữ liệu đã ghi ở mỗi nơi. Người vận hành có thể dùng flag đưa request sau về legacy, nhưng việc khôi phục dữ liệu trước đó vẫn cần kế hoạch riêng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://martinfowler.com/bliki/StranglerFigApplication.html).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
