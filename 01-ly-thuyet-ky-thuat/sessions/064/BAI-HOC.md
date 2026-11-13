# Session 064 — Typed view, raw JSON và data fidelity

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài này, bạn có thể giải thích vì sao một request không gửi `enabled` phải được xử lý khác request gửi `enabled=false`. Bạn sẽ viết `DecodeFlag` để giữ được các trường hợp thiếu, null, false và true, rồi dùng kết quả đó để quyết định cập nhật cấu hình mà không làm mất ý định của client.

## 2. Fundamental concepts

Giả sử một thiết bị đang có cấu hình `enabled=true`, nghĩa là tính năng đang bật. Người dùng chỉ sửa tên thiết bị, nên ứng dụng gửi PATCH với tên mới và không gửi thuộc tính `enabled`. Backend phải giữ nguyên trạng thái bật, vì người dùng chưa yêu cầu thay đổi nó. Nếu backend đọc request vào một struct chỉ có `Enabled bool`, giá trị mặc định `false` của Go có thể khiến lần đổi tên này vô tình tắt tính năng.

Vấn đề ở đây là phải giữ được cả giá trị lẫn thông tin client có gửi thuộc tính hay không. Trong JSON, `{}` không có thuộc tính `enabled`, còn `{"enabled":false}` có gửi thuộc tính và yêu cầu đặt nó bằng false. Đây là khác biệt về presence, tức sự có mặt của thuộc tính trong request. Khi handler biết thuộc tính có mặt hay không, nó mới quyết định đúng giữa giữ nguyên cấu hình và cập nhật cấu hình.

Giá trị `null` tạo thêm một trường hợp cần được quy định rõ trong API. Chẳng hạn, API có thể cho phép `{"enabled":null}` xóa cấu hình riêng để thiết bị dùng giá trị mặc định của hệ thống; một API khác có thể từ chối null vì thiết bị luôn phải có trạng thái bật hoặc tắt. Pointer `*bool` thường phân biệt được false với nil, nhưng khi decode JSON thông thường, cả thuộc tính thiếu lẫn null đều có thể thành nil. Vì vậy, bài này dùng `json.RawMessage` để giữ phần JSON của từng thuộc tính trước khi quyết định đọc nó thành bool.

Chương trình dưới đọc ba request mà không áp dụng thay đổi lên thiết bị. Nó tìm khóa `enabled` trong map trước, rồi mới xem phần JSON còn giữ lại là null hay false. Đây là bước giúp handler tránh mất ý định của người dùng ngay lúc đọc request.

Chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Typed view chỉ giữ những gì type biểu diễn được; raw JSON có thể còn fields mà code chưa biết. Khi chuyển đổi dữ liệu, hãy hỏi field nào cần hiểu và field nào cần giữ nguyên để không mất ý nghĩa.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	for _, raw := range []string{`{}`, `{"enabled":null}`, `{"enabled":false}`} {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &fields); err != nil {
			panic(err)
		}
		value, present := fields["enabled"]
		if !present {
			fmt.Println("missing")
			continue
		}
		fmt.Println("present", string(value))
	}
}

// Output:
// missing
// present null
// present false
```

Dòng `missing` cho biết request đầu tiên không đề cập tới `enabled`, nên handler có thể giữ cấu hình đang có. Hai dòng bắt đầu bằng `present` cho biết client đã gửi thuộc tính; phần phía sau vẫn giữ nguyên null hoặc false để bước xử lý tiếp theo phân biệt chúng. Chương trình chưa quyết định null có hợp lệ hay không, vì đó là quy tắc riêng của API chứ không phải quy tắc chung của JSON.

Bài học này còn áp dụng khi dữ liệu có số lớn hoặc những thuộc tính chưa được biết tới. Ví dụ, đọc một ID nguyên lớn vào `float64` có thể làm mất độ chính xác, còn đọc vào struct rồi marshal lại có thể bỏ thuộc tính lạ. Vì vậy, chỉ chuyển raw JSON sang kiểu cụ thể khi đã biết cần giữ những thông tin nào; việc đổi kiểu cho tiện dùng không được âm thầm thay nội dung mà client gửi.

## 5. Why & Trade-offs

Việc giữ raw JSON hoặc kiểu có presence hữu ích khi PATCH phải phân biệt không thay đổi với thay đổi thành zero, false hoặc null. Nếu decode quá sớm vào kiểu làm gộp những trường hợp này, core không còn đủ thông tin để sửa đúng ý người dùng. Người thiết kế nên chọn cách biểu diễn từ quy tắc cập nhật của API, thay vì chọn bool cho ngắn rồi tìm cách đoán lại sau đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/encoding/json#RawMessage).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
