# Session 062 — Request coalescing và distributed leases

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết `Start` để nhiều người đọc cùng key chia sẻ một lần fetch trong process. Sau đó, bạn có thể giải thích vì sao lease giữa các pod cần owner token khi release nhưng vẫn cần fencing hoặc version để chặn chủ cũ ghi muộn.

## 2. Fundamental concepts

Khi nhiều request cùng hỏi một thiết bị ngay lúc chưa có dữ liệu, mỗi request tự fetch có thể tạo một đợt tải trùng lên upstream. Request coalescing gom các read cùng key đang chạy để chúng chờ một lần fetch chung. Nó khác cache ở chỗ khi fetch xong, lần gọi tiếp theo sẽ bắt đầu fetch mới thay vì dùng lại kết quả cũ. Key vẫn phải tách tenant và quyền truy cập nếu những thông tin đó làm thay đổi dữ liệu.

Những người cùng đợi cần nhận được cùng kết quả, chứ không tranh nhau lấy một value từ channel. Lab lưu value và error trong Flight rồi đóng channel done để thông báo công việc đã xong. Một channel đã đóng cho phép mọi waiter đi tiếp và đọc kết quả được ghi trước đó. Nếu chỉ gửi value một lần vào channel chung, một người nhận được còn những người khác có thể tiếp tục đợi mãi.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Singleflight gom việc trùng trong một process; lease phối hợp quyền làm việc trong một khoảng thời gian. Lease hết hạn không làm worker cũ ngừng chạy, nên storage vẫn có thể cần fencing hoặc version checks để chặn stale writes.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	done := make(chan struct{})
	value := "snapshot"
	close(done)
	for i := 0; i < 2; i++ {
		<-done
		fmt.Println(value)
	}
}

// Output:
// snapshot
// snapshot
```

Chương trình in snapshot hai lần vì channel done đã đóng, nên cả hai lần nhận đều đi tiếp để đọc cùng value. Channel ở đây chỉ báo công việc đã xong, còn dữ liệu nằm trong biến riêng; nó không bị lấy mất bởi người nhận đầu tiên. Group dùng ý tưởng này để nhiều người đợi cùng Flight đọc được value và error sau khi fetch hoàn tất.

Khi các request nằm ở hai pod khác nhau, chúng không cùng dùng map hay mutex của Group. Hệ thống có thể dùng lease, tức quyền giữ một key trong thời gian hữu hạn, để điều phối công việc qua Redis. Giả sử pod A được giữ key tới giây 10 nhưng công việc chưa xong, còn pod B lấy lease mới ở giây 11. A vẫn có thể đang chạy ở giây 12, vì thời hạn lease chỉ làm quyền giữ key hết hiệu lực chứ không tự dừng goroutine của A.

Owner token là mã nhận diện riêng cho mỗi lần lấy lease, để khi release, A chỉ được xóa key nếu key vẫn chứa mã của A. Phép so owner và xóa phải nguyên tử; nếu chỉ DEL, A sẽ xóa lease của B, còn GET rồi DEL riêng vẫn có thể gặp thay đổi ở giữa hai lệnh. Tuy nhiên owner token chỉ bảo vệ bước xóa khóa, chưa ngăn A ghi kết quả cũ sau khi lease đã mất. Muốn chặn lần ghi đó, nơi nhận dữ liệu phải kiểm tra fencing token tăng dần hoặc expected version, rồi từ chối writer mang số cũ.

## 5. Why & Trade-offs

Coalescing hữu ích khi nhiều người cùng đọc một dữ liệu vào đúng lúc fetch còn chạy, vì upstream chỉ phải xử lý một lần trong process đó. Sau khi fetch kết thúc, Group không giữ kết quả cho request tới sau, nên nếu muốn dùng lại dữ liệu còn mới bạn phải thiết kế cache riêng. Khi chạy nhiều pod, việc gom trong bộ nhớ cũng không thay cho lease chung và các biện pháp chặn chủ cũ ghi muộn.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
