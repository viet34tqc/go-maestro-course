# Session 001 — Syntax, scope và control flow

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách dùng biến, vòng lặp và switch để đếm trạng thái và tìm vị trí đầu tiên.

## 2. Fundamental concepts

Một biến chỉ được dùng trong phạm vi, hay scope, nơi nó được khai báo. Cú pháp := có thể tạo biến mới khi dùng trong khối con, dù bên ngoài đã có một biến cùng tên. Nếu mục đích là cập nhật biến ngoài, bạn cần dùng phép gán = thay vì vô tình tạo một biến khác.

Vòng lặp for giúp bạn đọc lần lượt các trạng thái, còn switch chọn cách xử lý cho từng chuỗi cụ thể. Summarize của bài phân biệt đúng "up" với "down" và xem mọi chuỗi khác là Unknown, kể cả "UP" viết hoa. Để đánh dấu chưa tìm thấy trạng thái up, FirstUp dùng -1 vì vị trí 0 là một kết quả tìm được hợp lệ.

Chương trình sau vừa đếm ba nhóm trạng thái vừa ghi lại vị trí up đầu tiên. Hãy theo dõi first từ -1 sang 1 ở lần gặp up đầu, rồi xem vì sao nó không bị đổi khi gặp up tiếp theo. Bạn có thể chạy chương trình hoàn chỉnh để đối chiếu từng biến được in.

## 3. Mental model

Scope giống phạm vi một tờ giấy nháp: biến được khai báo ở đâu thì chỉ dùng được trong phạm vi đó. Khi gặp :=, hãy hỏi đây là biến mới hay biến đã có; đặc biệt chú ý một block bên trong có thể che biến bên ngoài.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	first := -1
	up, down, unknown := 0, 0, 0
	for i, state := range []string{"down", "up", "UP", "up"} {
		switch state {
		case "up":
			up++
			if first == -1 {
				first = i
			}
		case "down":
			down++
		default:
			unknown++
		}
	}
	fmt.Println(up, down, unknown, first)
}

// Output:
// 2 1 1 1
```

Kết quả có hai up, một down và một trạng thái khác là UP, nên ba bộ đếm lần lượt bằng 2, 1 và 1. First bằng 1 vì đó là chỉ số đầu tiên chứa đúng chuỗi up. Điều kiện first == -1 giữ giá trị ấy nguyên vẹn ở những lần gặp up sau.

Đoạn bổ sung tạo một x mới chỉ tồn tại trong if, nên dòng in bên trong dùng 2 còn dòng bên ngoài vẫn dùng 7. Đây là ví dụ về hai biến trùng tên nhưng thuộc hai phạm vi khác nhau. Bạn đặt đoạn này trong main với import fmt.

```go
x := 7
if x := 2; x > 0 { fmt.Println(x) } // 2
fmt.Println(x) // 7
```

## 5. Why & Trade-offs

Khi chỉ có ít nhóm trạng thái cố định, switch giúp người đọc nhìn rõ nhánh nào thuộc nhóm nào và nhánh default xử lý dữ liệu còn lại. Nếu các nhóm được cấu hình hoặc mở rộng thường xuyên, map có thể phù hợp hơn nhưng vẫn cần quy tắc cho key không hợp lệ. Không tự chuyển chữ thường nếu yêu cầu hiện tại đang phân biệt hoa/thường.

Trong vòng lặp, continue chỉ bỏ phần còn lại của lượt hiện tại, còn break thoát cấu trúc vòng lặp hoặc switch gần nhất. Khi thêm các lệnh ấy, hãy xác định chính xác phần nào sẽ không còn chạy để tránh bỏ sót cập nhật bộ đếm.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Short_variable_declarations](https://go.dev/ref/spec#Short_variable_declarations); [Go official: spec#For_statements](https://go.dev/ref/spec#For_statements).
