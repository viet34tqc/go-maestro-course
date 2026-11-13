# Session 010 — Defined types và aliases

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt kiểu có tên mới với alias. Bạn cũng sẽ biết cách đọc và kiểm tra TenantID.

## 2. Fundamental concepts

Khai báo type TenantID string tạo một kiểu có tên riêng, gọi là defined type, dù dữ liệu bên dưới vẫn biểu diễn bằng string. Nhờ kiểu riêng, các API có thể diễn đạt rõ tham số đang cần là tenant ID thay vì một chuỗi bất kỳ. Nếu đã có một biến string, bạn thường phải chuyển kiểu rõ ràng khi đưa nó thành TenantID.

Khai báo có dấu bằng lại có ý nghĩa khác: type LegacyTenantID = TenantID chỉ đặt thêm tên cho cùng kiểu, gọi là alias. Một LegacyTenantID vẫn chính là TenantID, nên hai tên dùng được với nhau mà không cần chuyển kiểu. Alias hữu ích khi đổi tên API nhưng muốn mã dùng tên cũ tiếp tục hoạt động.

Chương trình sau bỏ khoảng trắng của chuỗi rồi chuyển thành TenantID. Biến old dùng tên LegacyTenantID nhưng nhận trực tiếp id, bởi hai tên cùng chỉ một kiểu. Bạn hãy theo dõi phép gán và phép so sánh để thấy alias không tạo một lớp dữ liệu mới.

## 3. Mental model

Defined type giống một nhãn phân biệt ý nghĩa, dù dữ liệu bên dưới vẫn là string hoặc số. Alias chỉ là tên khác của cùng type. Chọn theo việc compiler có cần ngăn bạn truyền nhầm hai loại giá trị hay không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

type TenantID string
type LegacyTenantID = TenantID

func main() {
	raw := " tenant-a "
	id := TenantID(strings.TrimSpace(raw))
	var old LegacyTenantID = id
	fmt.Println(id, old, id == old)
}

// Output:
// tenant-a tenant-a true
```

Cả hai biến in cùng nội dung tenant-a và so sánh bằng nhau. Việc bỏ khoảng trắng do strings.TrimSpace thực hiện trước khi chuyển kiểu; bản thân TenantID không tự thêm bước kiểm tra hoặc chuẩn hóa nào. Trong lab, ParseTenantID gom các bước đọc và kiểm tra ấy vào một hàm.

Đoạn bổ sung chuyển một biến string thành TenantID rồi chuyển lại thành string khi in. Các phép chuyển kiểu này làm rõ nơi dữ liệu đi qua ranh giới kiểu, nhưng không tự chứng minh chuỗi là ID hợp lệ. Bạn dùng lại các khai báo kiểu và import fmt ở trên.

```go
var raw string = "a"
id := TenantID(raw)
fmt.Println(string(id)) // a: chuyển kiểu rõ ràng
```

## 5. Why & Trade-offs

Kiểu có tên riêng giúp giảm nhầm lẫn giữa các chuỗi có mục đích khác nhau và cho phép khai báo phương thức riêng trong package tạo kiểu. Tuy nhiên, người gọi vẫn có thể tự viết TenantID("") và tạo giá trị không đạt quy tắc của ParseTenantID. Hàm parse là đường kiểm tra nên dùng, không phải một hàng rào mà ngôn ngữ bắt mọi giá trị đều đi qua.

Nếu muốn hạn chế cách tạo dữ liệu hơn, bạn có thể dùng struct có trường string riêng và chỉ công bố phương thức đọc. Khi làm vậy, vẫn cần quyết định giá trị mặc định rỗng của struct có dùng được hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Type_declarations](https://go.dev/ref/spec#Type_declarations); [Effective Go](https://go.dev/doc/effective_go).
