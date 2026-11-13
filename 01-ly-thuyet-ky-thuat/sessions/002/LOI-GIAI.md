# Session 002 — Lời giải: Primitive types, conversions và assertions

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

value.(int) sẽ panic nếu giá trị đang nằm trong any không đúng là int. Ngay cả khi assertion thành công, uint16 vẫn có thể làm mất bit nếu số quá lớn. Vì vậy cần xử lý loại đầu vào trước, kiểm tra miền tiếp theo và chỉ chuyển ở cuối.

Nếu bên gọi đã biết dữ liệu luôn là số nguyên, tham số int64 diễn đạt yêu cầu rõ hơn và giảm các nhánh kiểm tra lúc chạy. Any phù hợp khi ranh giới thực sự cần nhận một vài cách biểu diễn khác nhau, nhưng khi dùng nó bạn phải ghi rõ những kiểu được nhận và cách báo lỗi với phần còn lại.


## Đáp án bài tập 3 (đoán kết quả)

Kết quả là `false 1 2 2.5`. Giá trị trong any có kiểu cụ thể int64, nên câu hỏi nó có phải int hay không nhận false. Phép assertion không tự chuyển giữa hai kiểu số nguyên ấy.

Biến n bằng 257 nhưng uint8 chỉ giữ được phần biểu diễn hẹp, nên giá trị sau chuyển là 1. Ở hai biểu thức cuối, 5/2 là phép chia số nguyên nên bỏ phần lẻ, còn float64(5)/2 thực hiện chia số thực nên giữ 2.5. Các kết quả ấy cho thấy kiểm tra kiểu, chuyển kiểu và tính toán đều cần được xét riêng.

## Đáp án bài tập 4 (tìm lỗi)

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


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session002

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
