# Session 072 — Protobuf, presence và protojson

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nhận ra lúc nào client bỏ field và lúc nào client gửi rõ zero, để PATCH không cập nhật ngoài ý muốn. Bạn cũng cần giải thích vì sao generated protobuf phải dùng cách kiểm tra presence và tạo JSON phù hợp với schema.

## 2. Fundamental concepts

Giả sử cấu hình thiết bị đang có limit=10 và người dùng chỉ muốn sửa tên thiết bị. Nếu request không gửi limit mà backend đọc nó như giá trị 0, giới hạn có thể bị xóa ngoài ý muốn. Protobuf presence là khả năng biết field, tức một thuộc tính của message, có thực sự được gửi hay không. Với PATCH, thông tin này quan trọng ngang với giá trị vì bỏ field và gửi rõ số 0 có thể là hai yêu cầu khác nhau.

Trong proto3, cách kiểm tra presence phụ thuộc cách khai báo field, chẳng hạn optional hoặc message; getter trả 0 một mình chưa nói được field có mặt. Lab dùng pointer trong struct JSON để minh họa sự khác nhau giữa thiếu và explicit zero, chứ không đọc protobuf wire. Với dữ liệu trên wire, field number nhận diện thuộc tính nên phải giữ ổn định và reserve phù hợp khi bỏ field. Sửa generated Go bằng tay sẽ không thay schema và dễ bị ghi đè ở lần generate tiếp theo.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Protobuf schema xác định ý nghĩa của field numbers và presence trên wire. JSON là một biểu diễn khác của message, nên hãy kiểm tra quy tắc protojson thay vì suy ra từ encoding/json của struct Go thông thường.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	type patch struct {
		Limit *int `json:"limit"`
	}
	for _, raw := range []string{`{}`, `{"limit":0}`} {
		var p patch
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			panic(err)
		}
		fmt.Println(p.Limit != nil)
	}
}

// Output:
// false
// true
```

Hai dòng false và true cho biết request đầu không gửi limit, còn request sau gửi limit=0 nên pointer khác nil. Mô hình pointer này thường gộp missing và null, vì thế không tự giải quyết API cần phân biệt cả ba trường hợp. Khi generated protobuf được đưa ra JSON, phải dùng ProtoJSON theo schema: int64 thường là chuỗi, Timestamp là chuỗi thời gian chuẩn và enum thường dùng tên. encoding/json trên struct generated không thay thế những quy tắc đó; test cần có số lớn và field có presence để bắt sai khác.

## 5. Why & Trade-offs

Protobuf phù hợp khi các service cần chia sẻ schema và tạo client từ cùng một mô tả. Nhóm phát triển vẫn phải quyết định field nào cần presence và giữ các artifact generated khớp schema. Với PATCH hoặc JSON công khai, sự tương thích không chỉ là code compile mà còn là client có phân biệt được missing, zero và những dạng ProtoJSON đã thống nhất hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional