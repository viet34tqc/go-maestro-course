# Session 002 — Primitive types, conversions và assertions

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách kiểm tra kiểu và miền số trước khi chuyển dữ liệu thành uint16.

## 2. Fundamental concepts

Conversion, hay chuyển kiểu, tạo giá trị ở kiểu đích từ một giá trị đang có. Khi chuyển số sang kiểu hẹp hơn, Go có thể bỏ bớt bit thay vì báo rằng số không còn nằm trong miền mong muốn. Do đó chuyển sang uint16 chưa phải là kiểm tra một giá trị có phải cổng mạng hợp lệ hay không.

Type assertion lại làm việc khác: nó kiểm tra kiểu cụ thể đang nằm trong any. Một int64(80) không tự trở thành int khi bạn hỏi value.(int). ParsePort dùng type switch để chọn riêng các kiểu được chấp nhận, đổi dữ liệu về int64 để kiểm tra miền 1..65535, rồi mới chuyển sang uint16.

Chương trình sau đặt int64 trong any rồi thử kiểm tra int, đồng thời chuyển một số vượt miền uint16 sang kiểu đó. Bạn hãy phân biệt bước hỏi kiểu với bước thay cách biểu diễn số. Phần cuối dùng ParseInt để cho thấy việc đọc chuỗi trả cả giá trị lẫn lỗi.

## 3. Mental model

Type cho biết một giá trị được phép tham gia những phép toán nào. Conversion là bạn chủ động yêu cầu đổi cách biểu diễn; nó không tự chứng minh giá trị mới còn đúng với ý nghĩa nghiệp vụ.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var input any = int64(80)
	_, ok := input.(int)
	n := int64(65537)
	fmt.Println(ok, uint16(n))
	parsed, err := strconv.ParseInt("8080", 10, 64)
	fmt.Println(parsed, err)
}

// Output:
// false 1
// 8080 <nil>
```

Assertion trả false vì int64 và int là hai kiểu khác nhau, dù đều biểu diễn số nguyên. Giá trị 65537 thành 1 khi chuyển sang uint16, cho thấy số sai có thể biến thành một cổng khác trông hợp lệ. Còn chuỗi 8080 đọc được bình thường và cho nil error; vẫn cần kiểm tra miền sau khi parse.

Đoạn bổ sung so sánh phép chia số nguyên với phép chia sau khi chuyển sang float64. Với số nguyên, phần lẻ bị bỏ nên 5/2 cho 2, còn số thực giữ được 2.5. Bạn dùng import fmt và đặt đoạn này trong main.

```go
fmt.Println(5/2, float64(5)/2) // 2 2.5
```

## 5. Why & Trade-offs

ParsePort chỉ nhận những kiểu đã công bố: int, int64 và string số thập phân. Nó không nhận float, uint16 hoặc nil chỉ vì các giá trị ấy có thể trông giống một cổng. Bài cũng không bỏ khoảng trắng trong string, nên quy tắc ParseInt được giữ nguyên thay vì âm thầm sửa dữ liệu đầu vào.

Luôn kiểm tra lỗi đọc chuỗi trước khi dùng số, rồi kiểm tra miền trước khi chuyển sang kiểu nhỏ. Nếu API thực tế chỉ cần một kiểu số nguyên, nhận int64 trực tiếp sẽ giúp trình biên dịch bắt nhầm kiểu sớm hơn so với nhận any.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Conversions](https://go.dev/ref/spec#Conversions); [Go official: spec#Type_assertions](https://go.dev/ref/spec#Type_assertions); [Go official: strconv@go1.25.0](https://pkg.go.dev/strconv@go1.25.0).
