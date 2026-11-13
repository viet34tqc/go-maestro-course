# Session 012 — Lời giải: Interfaces, method sets và assertions

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

ReadName trước hết kiểm tra v có đáp ứng Namer bằng dạng assertion trả thêm ok. Nếu ok là false, hàm trả chuỗi rỗng và false ngay, vì đầu vào không có khả năng đọc tên mà hàm cần. Nếu ok là true, hàm gọi n.Name và trả tên cùng true.

Không cần loại riêng typed nil trong lời giải này, vì bài đã quy định Name của *Device tự xử lý receiver nil. Do đó một interface chứa (*Device)(nil) vẫn đi qua nhánh thành công và trả "(nil)", true. Bạn không nên suy rộng cách xử lý ấy cho phương thức của kiểu khác chưa công bố rằng nó nhận nil.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}
```

## Đáp án bài tập 2

Name chỉ nằm trong tập phương thức của *Device theo khai báo hiện có. Vì thế *Device đáp ứng Namer nhưng Device không đáp ứng, dù một số lời gọi d.Name vẫn được Go tự lấy địa chỉ giúp. Interface embedding chỉ bổ sung yêu cầu phương thức, không tạo cơ chế kế thừa lớp.

Một interface bằng nil khi nó không chứa cả kiểu cụ thể lẫn giá trị. Khi chứa (*Device)(nil), nó vẫn giữ kiểu *Device nên khác nil. Lời gọi Name an toàn trong bài là do tác giả phương thức đã viết nhánh kiểm tra nil, chứ không phải do interface tự bảo vệ.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session012

go 1.25.0
```

### `reference.go`

```go
package a03

type Namer interface{ Name() string }
type Device struct{ Value string }

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}

type Named interface {
	Namer
	Valid() bool
}

var _ Namer = (*Device)(nil)

func ReadName(v any) (string, bool) {
	n, ok := v.(Namer)
	if !ok {
		return "", false
	}
	return n.Name(), true
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a03

import (
	"fmt"
	"testing"
)

func TestReadName(t *testing.T) {
	if got, ok := ReadName(&Device{Value: "edge"}); !ok || got != "edge" {
		t.Fatal(got, ok)
	}
	for _, v := range []any{nil, 23, Device{Value: "value"}} {
		if _, ok := ReadName(v); ok {
			t.Fatal("unexpected method set", v)
		}
	}
	var d *Device
	var n Namer = d
	if n == nil {
		t.Fatal("typed nil is not nil interface")
	}
	if got, ok := ReadName(n); !ok || got != "(nil)" {
		t.Fatal(got, ok)
	}
}

func Example() {
	name, ok := ReadName(&Device{Value: "edge"})
	fmt.Println(name, ok)
	// Output:
	// edge true
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
