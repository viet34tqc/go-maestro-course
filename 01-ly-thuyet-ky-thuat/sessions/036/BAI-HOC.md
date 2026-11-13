# Session 036 — HTTP server, middleware và streaming

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 030](../030/BAI-HOC.md); [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `NewHandler` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

HTTP handler vừa đọc dữ liệu request vừa quyết định status, header và body của response. Router chọn handler theo đường dẫn và phương thức; middleware bọc handler để làm việc chung như gắn header. Những bước này cần có thứ tự, vì khi bắt đầu ghi body thì phản hồi có thể đã được gửi đi.

Ví dụ đầu dùng httptest để gọi handler ngay trong bộ nhớ. Nó cho thấy cách chọn status 201 trước khi ghi nội dung, không cần mở cổng mạng.

## 3. Mental model

Một HTTP request đi qua chuỗi middleware rồi tới handler. Mỗi lớp nên có trách nhiệm rõ và biết response đã được ghi hay chưa; thứ tự middleware là một phần của behavior.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "created")
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("POST", "/devices", nil))
	fmt.Println(recorder.Code)
	fmt.Print(recorder.Body.String())
}

// Output:
// 201
// created
```

Handler đặt Content-Type rồi gọi WriteHeader với StatusCreated, nên recorder ghi nhận mã 201. Sau đó Fprintln ghi created cùng dấu xuống dòng vào body. Main đọc lại cả status và body, tạo đúng hai dòng kết quả được ghi dưới chương trình.

Nếu đảo thứ tự và ghi body trước, net/http sẽ tự chọn 200 cho lần ghi đầu. Gọi WriteHeader sau đó không đổi được mã đã gửi. Vì vậy cần hoàn tất kiểm tra đầu vào và chọn status trước bước Encode hoặc Write đầu tiên.

Ví dụ thứ hai: Sau khi đã gửi bản ghi đầu trong NDJSON stream, handler không thể đổi HTTP status thành 500 giữa chừng. Nó cần một quy ước lỗi trong stream hoặc đóng stream. Flush giúp đẩy dữ liệu ra sớm nhưng không làm phản hồi đã gửi quay lại trạng thái chưa bắt đầu.

## 5. Why & Trade-offs

Hãy kiểm tra dữ liệu và quyết định status trước lần ghi body đầu tiên. Với stream, cần quy ước trước cách báo lỗi sau khi đã gửi một phần dữ liệu, vì lúc đó không đổi được mã HTTP. Giới hạn body và decoder chặt giúp phát hiện dữ liệu sai sớm, trước khi handler thực hiện công việc tiếp theo.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/net/http)
- [Tài liệu chính thức 2](https://pkg.go.dev/net/http/httptest)
