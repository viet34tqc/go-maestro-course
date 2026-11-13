# Session 023 — Custom serialization

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách đọc Port từ JSON, kiểm tra miền giá trị và luôn xuất dạng số.

## 2. Fundamental concepts

Một kiểu Go có thể tự quy định cách đọc và ghi JSON bằng hai phương thức UnmarshalJSON và MarshalJSON. Với Port trong bài, đầu vào có thể là số nguyên 80 hoặc chuỗi "80", nhưng đầu ra luôn là số JSON. Quy tắc định dạng gửi ra ngoài, thường gọi là wire format, nhờ vậy không đổi theo cách đầu vào được viết.

Kiểm tra cú pháp JSON chỉ là bước đầu. Port còn phải nằm trong miền 1..65535, và bài không nhận null, số có phần lẻ, số viết dạng mũ hay các kiểu bool/object. Khi đọc dữ liệu mới, bạn nên giữ nó trong biến tạm rồi chỉ gán Port sau khi mọi kiểm tra đạt; như vậy một lần đọc sai không phá giá trị cũ.

Chương trình sau chỉ minh họa phần ghi JSON. Khi Port hợp lệ, MarshalJSON tạo các byte biểu diễn số; khi Port bằng 0, nó trả lỗi thay vì ghi một cổng ngoài miền. Bạn chạy chương trình độc lập để đối chiếu hai đường xử lý ấy.

## 3. Mental model

Type trong chương trình và dữ liệu trên wire là hai cách biểu diễn khác nhau. Custom serialization là chỗ quyết định chuyển đổi giữa chúng; hãy kiểm tra chiều đi lẫn chiều về, nhất là dữ liệu thiếu hoặc không hợp lệ.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Port int

func (p Port) MarshalJSON() ([]byte, error) {
	if p < 1 || p > 65535 {
		return nil, fmt.Errorf("invalid port")
	}
	return []byte(strconv.Itoa(int(p))), nil
}

func main() {
	b, err := json.Marshal(Port(80))
	fmt.Println(string(b), err)
	_, err = json.Marshal(Port(0))
	fmt.Println(err != nil)
}

// Output:
// 80 <nil>
// true
```

Dòng 80 <nil> cho biết kết quả JSON là số 80 và không có lỗi. Dòng true ở sau cho biết json.Marshal đã nhận lại lỗi từ MarshalJSON của Port(0). Bên ngoài vẫn gọi API json.Marshal như thường, nhưng quy tắc riêng của Port được áp dụng qua phương thức đã khai báo.

Đoạn bổ sung minh họa cách giữ một giá trị cũ bằng biến tạm. Chuỗi 70000 đổi được thành int, nhưng không qua kiểm tra miền cổng, nên old vẫn là 80. Bạn dùng lại Port và import strconv, fmt trong main để thử đoạn này.

```go
old := Port(80)
n, err := strconv.Atoi("70000")
if err == nil && n >= 1 && n <= 65535 { old = Port(n) }
fmt.Println(old) // 80: số mới ngoài miền nên giữ giá trị cũ
```

## 5. Why & Trade-offs

Không gọi json.Marshal(p) ngay bên trong p.MarshalJSON, vì json.Marshal lại chọn chính phương thức ấy và gọi lặp vô hạn. Với Port, chuyển sang int hoặc tạo chuỗi số bằng strconv đã đủ; các kiểu phức tạp hơn có thể dùng kiểu phụ không mang cùng phương thức. Cần phân biệt kiểu mới với alias để không vô tình giữ nguyên tập phương thức cần tránh.

Việc đọc vào biến tạm chỉ bảo đảm nếu dữ liệu mới không hợp lệ thì giá trị cũ không bị sửa dở. Nó không tạo khóa hay thao tác nguyên tử cho nhiều goroutine. Nếu nhiều bên cùng đọc/ghi Port, cách bảo vệ dữ liệu vẫn phải được thiết kế riêng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: JSON](https://pkg.go.dev/encoding/json); [Effective Go](https://go.dev/doc/effective_go).
