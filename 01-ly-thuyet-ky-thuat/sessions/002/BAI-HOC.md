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

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Conversions](https://go.dev/ref/spec#Conversions); [Go official: spec#Type_assertions](https://go.dev/ref/spec#Type_assertions); [Go official: strconv@go1.25.0](https://pkg.go.dev/strconv@go1.25.0).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParsePort(any) (uint16,error) để chỉ nhận ba kiểu cụ thể là int, int64 và string. Với string, hãy dùng strconv.ParseInt ở cơ số 10 và giữ nguyên quy tắc đọc của nó, không tự bỏ khoảng trắng. Sau khi đọc được số, hàm chỉ chấp nhận miền 1..65535 rồi mới chuyển sang uint16. Float, uint16, nil, số bị tràn khi parse và những kiểu khác đều cần được trả bằng lỗi thay vì cố chuyển đổi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao không dùng uint16(value.(int)) ngay? Khi nào nên nhận int64 thay any để kiểm tra kiểu từ lúc biên dịch?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
var v any = int64(80)
_, ok := v.(int)
n := int64(257)
fmt.Println(ok, uint8(n), 5/2, float64(5)/2)
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
n := int64(65537)
port := uint16(n)
fmt.Println(port)
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a18 contains the student exercise.
package a18

func ParsePort(value any) (uint16, error) {
	panic("exercise not implemented")
}
```


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

ParsePort dùng type switch để nhận int, int64 hoặc string. Hai kiểu số nguyên được đưa về int64; với string, hàm gọi strconv.ParseInt ở cơ số 10 và trả lỗi có bọc %w nếu parse không thành công. Các kiểu khác bị từ chối ngay, không thử chuyển bằng những đường ngầm.

Sau khi đã có n, hàm kiểm tra n có nằm trong 1..65535 hay không. Chỉ nhánh hợp lệ mới thực hiện uint16(n), nên việc cắt bit không thể biến số ngoài miền thành một cổng khác. Thứ tự này là phần quan trọng của lời giải, không phải chỉ cần chọn đúng cú pháp chuyển kiểu.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func ParsePort(value any) (uint16, error) {
	var n int64
	switch v := value.(type) {
	case int:
		n = int64(v)
	case int64:
		n = v
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid port: %w", err)
		}
		n = parsed
	default:
		return 0, fmt.Errorf("unsupported port type %T", value)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port outside 1..65535: %d", n)
	}
	return uint16(n), nil
}
```

### Đáp án bài tập 2

value.(int) sẽ panic nếu giá trị đang nằm trong any không đúng là int. Ngay cả khi assertion thành công, uint16 vẫn có thể làm mất bit nếu số quá lớn. Vì vậy cần xử lý loại đầu vào trước, kiểm tra miền tiếp theo và chỉ chuyển ở cuối.

Nếu bên gọi đã biết dữ liệu luôn là số nguyên, tham số int64 diễn đạt yêu cầu rõ hơn và giảm các nhánh kiểm tra lúc chạy. Any phù hợp khi ranh giới thực sự cần nhận một vài cách biểu diễn khác nhau, nhưng khi dùng nó bạn phải ghi rõ những kiểu được nhận và cách báo lỗi với phần còn lại.


### Đáp án bài tập 3 (đoán kết quả)

Kết quả là `false 1 2 2.5`. Giá trị trong any có kiểu cụ thể int64, nên câu hỏi nó có phải int hay không nhận false. Phép assertion không tự chuyển giữa hai kiểu số nguyên ấy.

Biến n bằng 257 nhưng uint8 chỉ giữ được phần biểu diễn hẹp, nên giá trị sau chuyển là 1. Ở hai biểu thức cuối, 5/2 là phép chia số nguyên nên bỏ phần lẻ, còn float64(5)/2 thực hiện chia số thực nên giữ 2.5. Các kết quả ấy cho thấy kiểm tra kiểu, chuyển kiểu và tính toán đều cần được xét riêng.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in 1 vì phép chuyển từ int64 sang uint16 không báo lỗi khi số vượt miền. Nó chỉ chuyển sang cách biểu diễn nhỏ hơn, khiến 65537 trở thành một số khác trông vẫn là cổng hợp lệ. Nếu kiểm tra miền sau phép chuyển, bạn đã mất thông tin số ban đầu.

Hãy kiểm tra n >= 1 và n <= 65535 khi n vẫn còn là int64, rồi chỉ chuyển ở nhánh đạt điều kiện. Khi n đến từ chuỗi, kiểm tra lỗi ParseInt trước bước kiểm tra miền. Không dùng một kết quả parse khi đi kèm error khác nil.

Một cách sửa cụ thể là:

```go
n := int64(65537)
if n < 1 || n > 65535 {
    fmt.Println("invalid port")
} else {
    fmt.Println(uint16(n))
}
```

Bạn có thể chạy các test trong phần tests của [bài học](../002/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session002

go 1.25.0
```

#### `reference.go`

```go
// Package a18 demonstrates Primitive types, conversion và type assertion.
package a18

import (
	"fmt"
	"strconv"
)

func ParsePort(value any) (uint16, error) {
	var n int64
	switch v := value.(type) {
	case int:
		n = int64(v)
	case int64:
		n = v
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid port: %w", err)
		}
		n = parsed
	default:
		return 0, fmt.Errorf("unsupported port type %T", value)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port outside 1..65535: %d", n)
	}
	return uint16(n), nil
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a18

import (
	"fmt"
	"testing"
)

func TestParsePort(t *testing.T) {
	for _, in := range []any{1, int64(65535), "443"} {
		got, err := ParsePort(in)
		if err != nil || got == 0 {
			t.Errorf("%v: %d %v", in, got, err)
		}
	}
	if got, err := ParsePort("443"); got != 443 || err != nil {
		t.Fatal(got, err)
	}
	for _, in := range []any{0, -1, int64(65536), "65536", " 80", "1.5", "999999999999999999999", float64(80), uint16(80), nil} {
		if _, err := ParsePort(in); err == nil {
			t.Errorf("accepted %T %v", in, in)
		}
	}
}

func Example() {
	port, err := ParsePort("443")
	fmt.Println(port, err)
	_, err = ParsePort(int64(65536))
	fmt.Println(err != nil)
	// Output:
	// 443 <nil>
	// true
}

func TestPortBoundaries(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want uint16
	}{{int(1), 1}, {int64(65535), 65535}, {"+80", 80}, {"00080", 80}} {
		got, err := ParsePort(tc.in)
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
	type customInt int
	if _, err := ParsePort(customInt(80)); err == nil {
		t.Fatal("named type accepted")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
