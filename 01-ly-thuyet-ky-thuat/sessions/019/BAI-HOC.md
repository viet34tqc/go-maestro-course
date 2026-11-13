# Session 019 — Delegation

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách viết lớp bọc reader đếm đủ byte, kể cả khi Read trả dữ liệu cùng lỗi.

## 2. Fundamental concepts

Delegation, hay ủy quyền, nghĩa là một đối tượng gọi thành phần bên trong để làm công việc chính. Decorator là lớp bọc thêm một việc trước hoặc sau lời gọi ấy, trong khi vẫn giữ cách dùng quen thuộc. CountingReader dùng cách này để đọc qua io.Reader bên trong và đếm tổng số byte đã đi qua nó.

Quy tắc quan trọng của io.Reader là một lần Read có thể trả cả dữ liệu lẫn lỗi. n cho biết bao nhiêu byte trong buffer vừa được điền, còn err báo tình trạng sau phần dữ liệu ấy. Vì vậy, gặp err khác nil không cho phép bạn bỏ qua n byte đã đọc được; bộ đếm phải ghi nhận chúng trước khi trả kết quả cho bên gọi.

Reader nhỏ dưới đây cố ý trả hai byte ok cùng io.EOF, là dấu hiệu đã hết dữ liệu. Chương trình không coi EOF là lý do bỏ hai byte ấy mà vẫn cộng chúng vào total. Đây là một chương trình độc lập để bạn thấy rõ hai kết quả của Read có thể cùng có ý nghĩa.

## 3. Mental model

Delegation giống một người nhận yêu cầu rồi chuyển phần việc chuyên môn cho dependency. Giá trị của lớp bọc nằm ở policy hoặc boundary mà nó giữ; nếu chỉ chuyển tiếp mọi thứ, hãy cân nhắc có cần lớp ấy không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"io"
)

type LastReader struct{}

func (LastReader) Read(p []byte) (int, error) { return copy(p, "ok"), io.EOF }

func main() {
	var r io.Reader = LastReader{}
	buf := make([]byte, 8)
	n, err := r.Read(buf)
	total := n
	fmt.Println(string(buf[:n]), total, err == io.EOF)
}

// Output:
// ok 2 true
```

Kết quả ok 2 true cho biết có hai byte hợp lệ và đồng thời đã tới cuối nguồn. Với CountingReader, việc cần làm là cộng đúng n vào tổng rồi trả nguyên n và err. Nếu chỉ cộng khi err bằng nil, bộ đếm sẽ thiếu dữ liệu ở những reader trả byte cuối cùng cùng lỗi.

Đoạn bổ sung hỏi riêng n có dương và err có khác nil hay không. Cả hai đều là true, nhắc rằng hai điều này không loại trừ nhau. Bạn dùng lại LastReader và import fmt từ chương trình trên.

```go
r := LastReader{}
n, err := r.Read(make([]byte, 8))
fmt.Println(n > 0, err != nil) // true true
```

## 5. Why & Trade-offs

Lớp bọc nên giữ thành phần bên trong bằng một trường có tên khi muốn tự kiểm soát những phương thức được công bố. Nếu nhúng một kiểu reader cụ thể còn có WriteTo, io.Copy có thể chọn WriteTo thay vì đi qua Read mà bạn dùng để đếm. Nhúng riêng interface io.Reader chỉ đưa ra phương thức Read đã khai báo trong interface ấy.

Bộ đếm trong bài là tổng byte đã đọc từ khi tạo CountingReader, nên gặp EOF không làm tổng trở về 0. Nếu cho nhiều goroutine cùng gọi lớp bọc, bạn còn cần đồng bộ bộ đếm và xem reader bên trong có hỗ trợ cách dùng ấy hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Interface_types](https://go.dev/ref/spec#Interface_types); [Effective Go](https://go.dev/doc/effective_go).
