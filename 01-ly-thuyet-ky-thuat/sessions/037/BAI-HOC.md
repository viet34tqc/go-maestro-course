# Session 037 — Upstream HTTP client engineering

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 036](../036/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Fetch` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi gọi dịch vụ bên ngoài, client cần kiểm soát thời gian chờ, cách tạo URL và lượng dữ liệu được phép đọc. Một query được nối bằng tay có thể bị hiểu sai khi tenant chứa ký tự &, / hoặc dấu cách. net/url giúp mã hóa từng giá trị theo đúng vai trò của nó.

Ví dụ đầu đặt tenant vào query bằng query.Set. Hãy so sánh URL được in với giá trị đọc lại để thấy ký tự đặc biệt được giữ nguyên ý nghĩa.

## 3. Mental model

HTTP client là một resource dùng lâu dài, không chỉ là một lệnh gọi URL. Hãy theo dõi connection, response body, timeout và dung lượng đọc để hiểu chi phí thật của mỗi upstream call.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	u, _ := url.Parse("https://example.test/api/device")
	query := u.Query()
	query.Set("tenant", "a&b")
	u.RawQuery = query.Encode()
	fmt.Println(u.String())
	fmt.Println(u.Query().Get("tenant"))
}

// Output:
// https://example.test/api/device?tenant=a%26b
// a&b
```

url.Parse tách URL thành các phần để ta không phải xử lý cả chuỗi bằng tay. query.Set đặt tenant thành một giá trị duy nhất, rồi query.Encode đổi dấu & trong a&b thành %26. Vì thế URL in ra chứa a%26b, còn u.Query().Get đọc lại đúng a&b.

Nếu nối trực tiếp tenant=a&b, dấu & sẽ bị hiểu thành dấu tách tham số. Cùng nguyên tắc đó, lab ghép /device vào base path rồi tạo query bằng net/url. Việc ghép URL đúng cần được kiểm tra riêng với timeout, status và nội dung response.

Ví dụ thứ hai: Nếu client.Do trả lỗi mạng, resp có thể nil nên chưa thể gọi resp.Body.Close. Khi Do thành công, body trở thành tài nguyên caller phải đóng ở mọi nhánh, kể cả nhánh status lỗi. Việc đọc body cũng cần có giới hạn để server xấu không khiến client dùng bộ nhớ vô hạn.

## 5. Why & Trade-offs

Client và Transport nên được dùng lại để tận dụng kết nối đã mở. Caller vẫn phải đóng body của từng response; đọc tới EOF khi phù hợp giúp tái sử dụng kết nối nhưng không nên drain vô hạn một body không đáng tin. Timeout giới hạn việc chờ ở client, không chứng minh server chưa thực hiện thao tác ghi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/net/http#Client)
- [Tài liệu chính thức 2](https://pkg.go.dev/net/url)
