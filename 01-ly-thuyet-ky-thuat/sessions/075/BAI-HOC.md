# Session 075 — Async jobs, action tracking và polling

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ mô tả một tác vụ dài bằng các trạng thái để client biết việc đã nhận hay đã hoàn tất. Khi viết Advance, bạn cần giữ trạng thái cuối khỏi callback muộn và biểu diễn đúng batch có cả thành công lẫn lỗi.

## 2. Fundamental concepts

Một lệnh reboot hàng trăm thiết bị có thể lâu hơn thời gian HTTP client nên chờ. Thay vì giữ request mở, API nhận việc và trả operation ID để client polling, tức hỏi trạng thái định kỳ. Cần phân biệt accepted là đã nhận việc với succeeded là đã thực hiện xong. Nếu chỉ trả một mã 202 mà không lưu cách tìm kết quả, client sẽ không biết việc đang chạy, đã lỗi hay chỉ bị mất liên lạc.

Lab dùng state machine, tức danh sách trạng thái cùng các bước chuyển được phép. Job bắt đầu queued, chuyển sang running rồi tới succeeded, failed hoặc partial; đã kết thúc thì không quay lại running chỉ vì callback cũ tới muộn. Với batch, partial phải có cả số thành công lẫn số lỗi để không biến một kết quả thiếu thành thành công toàn bộ. Việc chuyển trạng thái và kiểm tra version ở storage còn phải nguyên tử nếu nhiều worker có thể cập nhật cùng job.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Job là công việc có vòng đời dài hơn request khởi tạo nó. HTTP response nhận việc và kết quả thực thi là hai thời điểm khác nhau; job state phải cho caller biết đang ở thời điểm nào.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	allowed := func(from, to string) bool {
		return from == "queued" && to == "running" ||
			from == "running" && (to == "succeeded" || to == "failed" || to == "partial")
	}
	fmt.Println(allowed("running", "partial"))
	fmt.Println(allowed("succeeded", "running"))
}

// Output:
// true
// false
```

Chương trình nhận running tới partial và từ chối succeeded quay lại running, thể hiện rằng trạng thái cuối không bị callback muộn làm mở lại. Một tình huống khó hơn xảy ra khi worker gửi reboot xong rồi crash trước khi lưu succeeded. Queue bền vẫn có thể giao lại việc đó, nên cần idempotency hoặc operation ID để hỏi lại upstream thay vì retry toàn batch. Test state machine chưa chứng minh được tính bền vững hoặc hành vi crash giữa hai hệ thống.

## 5. Why & Trade-offs

Job bất đồng bộ phù hợp khi tác vụ lâu hoặc cần theo dõi kết quả từng item trong batch. API phải giữ được trạng thái, thời gian lưu kết quả và cách polling để người dùng không nhầm đã nhận việc với đã thực hiện xong. Khi worker có thể chạy lại sau crash, idempotency và đối chiếu operation quan trọng hơn việc chỉ chọn một queue lưu bền.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional