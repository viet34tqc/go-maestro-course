# Session 070 — Self-registration, descriptors và contracts

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu vì sao gateway cần cả các descriptor được import, thay vì chỉ một file mô tả service. Qua DescriptorOrder, bạn sẽ tạo thứ tự nạp đầy đủ và nhận ra file thiếu hoặc vòng lặp trước khi cấu hình được sử dụng.

## 2. Fundamental concepts

Khi một backend mới tham gia gateway, nó cần cho gateway biết service tên gì, nằm ở đâu và nhận những message nào. Self-registration là việc backend tự gửi các thông tin đăng ký đó. Descriptor là mô tả cấu trúc protobuf để bên nhận hiểu message, method và những file được import. Ví dụ device.proto dùng một kiểu trong common.proto thì gateway cần cả hai, chứ không chỉ tên method của device.

Lab thu nhỏ công việc này thành một graph phụ thuộc giữa các tên file. Khi đang đọc device mà gặp common, hàm đọc common trước rồi mới thêm device vào kết quả. Mỗi file có trạng thái chưa đọc, đang đọc hoặc đã đọc xong; gặp lại file đang đọc nghĩa là có vòng lặp, còn file đã đọc xong không cần thêm lần nữa. Sắp xếp danh sách import trước khi duyệt giúp cùng dữ liệu đầu vào luôn cho cùng thứ tự kết quả.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Descriptor là dữ liệu mô tả một service cần được hệ thống biết tới. Registration cần kiểm tra tính hợp lệ và trùng lặp trước khi công bố; mô tả service và khả năng service đang sống là hai thông tin khác nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	deps := map[string][]string{"device": {"common"}}
	seen := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		for _, dep := range deps[name] {
			visit(dep)
		}
		fmt.Println(name)
	}
	visit("device")
}

// Output:
// common
// device
```

Kết quả common rồi device cho thấy file được dùng xuất hiện trước file dùng nó. Chương trình nhỏ chỉ minh họa graph không có vòng lặp; hàm bài tập phải kiểm tra thêm file thiếu và vòng lặp để không trả một danh sách tưởng như hợp lệ. Với protobuf thật, còn phải đọc descriptor nhị phân và kiểm tra HTTP annotations nếu dùng transcoding. Khi bỏ API cũ, cũng cần biết entry nào do runtime quản lý và entry nào operator tạo, để không xóa nhầm cấu hình vẫn cần dùng.

## 5. Why & Trade-offs

Self-registration có ích khi các backend được triển khai độc lập và cần tự khai báo API với gateway. Nó cũng tạo ra việc phải quản lý entry cũ sau khi backend dừng hoặc bỏ method, nên người thiết kế cần ghi rõ phần nào được phép tạo và xóa từng entry. Nếu client cũ vẫn đang dùng schema trước, thay đổi descriptor phải được kiểm tra tương thích trước khi đưa cấu hình mới vào phục vụ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://protobuf.dev/programming-guides/proto3/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
