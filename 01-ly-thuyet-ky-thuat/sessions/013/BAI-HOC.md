# Session 013 — Constructors, encapsulation, DI và identity

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo bảng tra ID, từ chối ID trùng và truyền hàm lấy giờ để test.

## 2. Fundamental concepts

Trong Go, constructor là hàm khởi tạo thông thường, thường được đặt tên bắt đầu bằng New. Hàm này tập trung những việc cần làm trước khi đối tượng được dùng, như kiểm tra tham số và tạo map. Registry của bài là một bảng tra theo ID; việc giữ map trong trường riêng giúp bên ngoài phải đi qua Register để thêm dữ liệu theo cùng quy tắc.

Registry còn cần biết thời điểm một entry được tạo. Thay vì tự gọi time.Now ở mọi nơi, NewRegistry nhận một hàm lấy giờ từ bên gọi; cách truyền thành phần cần dùng từ ngoài vào này gọi là dependency injection. Khi chạy thật, bên gọi có thể truyền time.Now, còn khi test có thể truyền một hàm luôn trả cùng thời điểm để kiểm tra CreatedAt chính xác.

Ví dụ sau tách việc lấy giờ ra thành hàm clock và dùng nó khi thêm dữ liệu vào map. Clock cố định ở mốc Unix 0 nên mỗi lần chạy đều cho cùng kết quả. Chương trình chỉ minh họa mối quan hệ giữa ID, thời gian và phép tra bảng; các bước kiểm tra đầy đủ nằm trong lab.

## 3. Mental model

Constructor giống bước bàn giao một đối tượng đã có đủ dependencies để làm việc. ID() cho phép hỏi danh tính mà không mở quyền sửa field id; còn việc return pointer hay interface là hai quyết định riêng, cần giải thích riêng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	clock := func() time.Time { return time.Unix(0, 0).UTC() }
	entries := map[string]time.Time{}
	entries["router"] = clock()
	_, exists := entries["missing"]
	fmt.Println(entries["router"].Unix(), exists)
}

// Output:
// 0 false
```

Dữ liệu được thêm dưới key router có thời điểm Unix bằng 0, đúng với clock đã truyền. Phép tra missing trả false vì chưa có key ấy. Kết quả này cho thấy bạn có thể kiểm tra thời gian mà không cần sleep hoặc so sánh với một khoảng giờ xấp xỉ.

Đoạn tiếp theo tra lại key router đã được thêm ở ví dụ trước nên nhận true. Trong Register, chính phép tra tương tự được dùng trước khi ghi để phát hiện ID trùng. Bạn chạy đoạn này sau khi đã tạo entries trong main.

```go
_, exists := entries["router"]
fmt.Println(exists) // true; phải kiểm tra trước khi thêm ID trùng
```

## 5. Why & Trade-offs

Hàm khởi tạo cần từ chối clock nil để tránh đợi đến lúc đăng ký mới panic. Nó cũng cần tạo map trước lần ghi đầu và công bố rõ quy tắc ID trùng: bài này báo lỗi và giữ entry cũ. Một provider phải trả ID ổn định qua các lần gọi để bảng tra không thay đổi ý nghĩa.

Map giữ riêng không tự làm Registry an toàn khi nhiều goroutine cùng ghi. Nếu cần hỗ trợ đồng thời, phải bảo vệ cả bước kiểm tra trùng lẫn bước thêm bằng cùng một khóa, hoặc để một goroutine quản lý toàn bộ bảng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Function_declarations](https://go.dev/ref/spec#Function_declarations); [Effective Go](https://go.dev/doc/effective_go).
