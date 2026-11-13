# Session 059 — Telemetry, queues và backpressure

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết Admit để queue không vượt capacity khi nhiều goroutine cùng thêm event. Quan trọng hơn, bạn cần giải thích queue đầy nên dẫn tới bỏ, chờ hay từ chối trong từng loại dữ liệu, thay vì áp một chính sách cho cả telemetry và audit.

## 2. Fundamental concepts

Giả sử handler tạo event nhanh hơn tốc độ worker ghi event ra nơi nhận. Queue giúp hấp thụ một đợt tải ngắn, nhưng nếu cứ thêm mãi thì bộ nhớ cuối cùng sẽ đầy. Backpressure là cách hệ thống phản ứng khi bên nhận không theo kịp, chẳng hạn từ chối việc mới hoặc chờ trong thời gian hữu hạn. Chọn phản ứng nào phụ thuộc loại dữ liệu, không chỉ phụ thuộc việc dùng channel hay slice.

Lab dùng queue có capacity và bỏ item mới khi đã đầy, đồng thời đếm accepted và dropped. Cách này có thể phù hợp cho một số telemetry cho phép mất dữ liệu, nhưng không mặc nhiên phù hợp với audit bắt buộc phải lưu. Nếu thao tác chỉ được coi là thành công khi audit đã được giao bền vững, trả 200 rồi âm thầm bỏ audit sẽ vi phạm yêu cầu. Khi đó cần durable handoff hoặc báo lỗi theo quy tắc của thao tác.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Queue là nơi công việc chờ, không phải nơi làm biến mất quá tải. Nếu tốc độ vào liên tục lớn hơn tốc độ xử lý, queue tăng mãi trừ khi có giới hạn, từ chối hoặc giảm dữ liệu.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	queue := make(chan string, 1)
	for _, event := range []string{"a", "b"} {
		select {
		case queue <- event:
			fmt.Println("accepted", event)
		default:
			fmt.Println("dropped", event)
		}
	}
}

// Output:
// accepted a
// dropped b
```

Event a lấp chỗ duy nhất trong queue, nên event b bị từ chối ngay thay vì làm chương trình chờ người đọc. Hàm bài tập thêm mutex để hai goroutine không cùng thấy còn chỗ rồi làm queue vượt capacity. Metrics nên ghi độ dài queue và số event bị bỏ với các label có ít giá trị ổn định. Không dùng request ID hoặc device ID làm label nếu số giá trị có thể tăng không giới hạn; chi tiết từng request phù hợp hơn với log.

## 5. Why & Trade-offs

Queue giúp tách tốc độ tạo event khỏi tốc độ xử lý trong một đợt tải ngắn. Khi tải vượt sức xử lý lâu hơn, giới hạn queue buộc hệ thống bộc lộ lựa chọn chờ, từ chối hoặc bỏ dữ liệu thay vì âm thầm dùng hết bộ nhớ. Chính sách cho log có thể mất không nên được áp nguyên cho audit bắt buộc, vì người gọi hai loại dữ liệu đang cần những bảo đảm khác nhau.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://opentelemetry.io/docs/concepts/signals/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
