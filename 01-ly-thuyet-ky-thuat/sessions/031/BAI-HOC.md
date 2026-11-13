# Session 031 — Context fundamentals và propagation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 028](../028/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `ResolveTenant` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Giả sử một HTTP request gọi xuống DB để tìm cấu hình của khách hàng. Trong lúc DB còn làm việc, người dùng đóng kết nối hoặc thời gian cho phép đã hết. Các tầng xử lý cần biết việc đó để ngừng chờ và giải phóng tài nguyên. Context là đối tượng Go dùng để truyền thời hạn cùng tín hiệu hủy xuyên suốt công việc này.

Khi tạo context con từ context cha, ta giữ được tín hiệu hủy của cha và có thể đặt thêm thời hạn ngắn hơn. Điều này giúp từng tầng có một giới hạn thời gian riêng mà vẫn tuân theo giới hạn chung của request. Trong ví dụ dưới đây, hãy quan sát điều xảy ra với cả hai context khi gọi `cancelParent`.

## 3. Mental model

Context là tín hiệu cho một cây công việc rằng nên dừng hoặc đã hết thời gian. Nó không cưỡng ép dừng goroutine; từng thao tác phải nhận và kiểm tra tín hiệu đó.

## 4. Worked examples

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	parent, cancelParent := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(parent, 250*time.Millisecond)
	defer cancelChild()
	cancelParent()
	fmt.Println(parent.Err())
	fmt.Println(child.Err())
}

// Output:
// context canceled
// context canceled
```

`context.WithCancel` tạo `parent` và hàm `cancelParent` để báo hủy nó. `context.WithTimeout` lấy `parent` làm cha của `child`, đồng thời đặt giới hạn 250ms cho công việc con. `defer cancelChild()` bảo đảm tài nguyên dành cho context con được giải phóng khi `main` kết thúc, kể cả khi công việc hoàn tất sớm.

Khi `cancelParent()` chạy, tín hiệu hủy truyền tới `child`; chương trình không cần chờ hết 250ms. Vì thế cả `parent.Err()` lẫn `child.Err()` đều trả `context canceled`, đúng như hai dòng kết quả. Tuy nhiên, context chỉ báo rằng công việc nên dừng: hàm đang chạy vẫn phải chủ động kiểm tra hoặc gọi API có hỗ trợ context.

Lookup là hàm tra cứu được truyền vào để thực hiện công việc ở tầng dưới. Tenant là phạm vi khách hàng mà request đang xử lý.

Ví dụ thứ hai: Nếu request chỉ còn 50ms nhưng tầng lookup đặt timeout 250ms, context con vẫn hết hạn ở mốc 50ms của cha. Trong lab, WithTenant lưu tenant bằng kiểu key riêng; ResolveTenant đọc lại rồi truyền giá trị cho lookup. Context values phù hợp với dữ liệu đi theo request, không phải nơi thay thế mọi tham số nghiệp vụ hoặc toàn bộ cấu hình.

## 5. Why & Trade-offs

Khi viết handler, lấy context từ r.Context() rồi truyền tiếp qua các tầng. Tạo context.Background() ở giữa sẽ cắt liên hệ với request ban đầu, khiến công việc không còn nhận được tín hiệu client ngắt kết nối. Callback phải chủ động sử dụng ctx, chẳng hạn gọi QueryContext hoặc theo dõi ctx.Done; context không tự giết goroutine.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/context)
- [Tài liệu chính thức 2](https://go.dev/blog/context)
