# Session 067 — Boundary và contract testing

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết DecodeContract để kiểm tra cả cấu trúc JSON lẫn những giá trị endpoint cho phép. Sau bài này, bạn có thể giải thích chính sách field lạ ảnh hưởng client cũ và mới như thế nào, thay vì coi decoder nghiêm luôn là lựa chọn đúng.

## 2. Fundamental concepts

Một client có thể gửi JSON đọc được về cú pháp nhưng vẫn không hợp lệ với API. Chẳng hạn limit=1000 là số nguyên đúng kiểu, nhưng endpoint chỉ cho phép từ 1 đến 100 để tránh truy vấn quá lớn. Việc kiểm tra ở nơi nhận request giúp lỗi được trả trước khi core gọi provider hoặc database. Test quy tắc trao đổi dữ liệu cũng cần kiểm tra cách API xử lý input sai, không chỉ kiểm tra một request hợp lệ.

Lab chọn schema đóng, nghĩa là field ngoài danh sách đã biết sẽ bị từ chối. Khi client viết nhầm limti, decoder không âm thầm bỏ field rồi cho limit nhận zero. Sau khi decode object đầu tiên, hàm còn đọc tiếp để chắc không có JSON thứ hai phía sau. Đây là lựa chọn của bài; một API cam kết nhận field mới từ client tương lai có thể cần quy tắc bớt nghiêm hơn.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Contract test kiểm tra lời hứa ở boundary giữa hai bên. Fake có thể đúng với suy nghĩ của người viết nhưng sai với provider thật, nên cần biết mỗi test đang kiểm chứng boundary nào.

## 4. Worked examples

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func main() {
	type request struct {
		Limit int `json:"limit"`
	}
	for _, raw := range []string{`{"limit":10}`, `{"limti":10}`} {
		dec := json.NewDecoder(bytes.NewBufferString(raw))
		dec.DisallowUnknownFields()
		var r request
		err := dec.Decode(&r)
		fmt.Println(err == nil && r.Limit >= 1 && r.Limit <= 100)
	}
}

// Output:
// true
// false
```

Chương trình nhận limit=10 và từ chối limti=10 nhờ DisallowUnknownFields kết hợp với kiểm tra giá trị. Hàm bài tập còn kiểm tra tenant, null và dữ liệu thừa sau object đầu. Tenant ở đây là dữ liệu dùng để luyện decode, không phải lý do để tin tenant client tự khai trong quyết định quyền. Muốn chứng minh mã lỗi và response mà người dùng thấy còn cần gọi qua HTTP hoặc gRPC thật, vì test decoder chưa đi qua các bước đó.

## 5. Why & Trade-offs

Kiểm tra dữ liệu ở đầu vào phù hợp khi client hoặc upstream có thể gửi JSON không đúng điều endpoint mong đợi. Quy tắc cần nêu cả kiểu, giá trị và cách xử lý field mới để client biết thay đổi nào còn tương thích. Test decoder giúp phát hiện sai dữ liệu sớm, còn kiểm tra mã lỗi công khai vẫn cần đi qua lớp HTTP hoặc gRPC dùng decoder đó.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://pkg.go.dev/encoding/json#Decoder.DisallowUnknownFields).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
